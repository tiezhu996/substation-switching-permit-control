package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"gridpermit/internal/constants"
	"gridpermit/internal/dto"
	"gridpermit/internal/middleware"
	"gridpermit/internal/service"
	"gridpermit/internal/util"

	"github.com/gin-gonic/gin"
)

// ExecutionAckHandler exposes the immutable execution acknowledgement flow.
type ExecutionAckHandler struct {
	svc    *service.ExecutionAckService
	logger *slog.Logger
}

func NewExecutionAckHandler(svc *service.ExecutionAckService, logger *slog.Logger) *ExecutionAckHandler {
	return &ExecutionAckHandler{svc: svc, logger: logger}
}

func (h *ExecutionAckHandler) List(c *gin.Context) {
	var q dto.PageQuery
	_ = c.ShouldBindQuery(&q)
	q.Normalize()
	planID, _ := strconv.ParseUint(c.Query("plan_id"), 10, 64)
	list, total, err := h.svc.List(q.Page, q.PageSize, planID, c.Query("result"))
	if err != nil {
		h.wrapError(c, err, "ExecutionAck list failed")
		return
	}
	OK(c, pageResponse(list, total, q.Page, q.PageSize))
}

func (h *ExecutionAckHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "ExecutionAck[id] get: invalid id")
		return
	}
	ack, err := h.svc.Get(id)
	if err != nil {
		h.wrapError(c, err, "ExecutionAck get failed")
		return
	}
	OK(c, ack)
}

func (h *ExecutionAckHandler) Report(c *gin.Context) {
	var req dto.ExecutionReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "ExecutionAck report: "+err.Error())
		return
	}
	ack, plan, err := h.svc.Acknowledge(middleware.GetUserID(c), req.PlanID, req.StepID,
		req.Result, req.AbnormalDetail, c.GetString("request_id"))
	if err != nil {
		h.wrapError(c, err, "ExecutionAck report failed")
		return
	}
	OKWithMessage(c, "执行回执已记录", gin.H{"ack": ack, "plan": plan})
}

func (h *ExecutionAckHandler) wrapError(c *gin.Context, err error, ctx string) {
	var appErr *util.AppError
	if errors.As(err, &appErr) {
		c.Set("audit_detail", appErr.Message)
		h.logger.Warn("execution handler error", "context", ctx, "error", appErr.Error())
		Fail(c, appErrorStatus(appErr.Code), appErr.Code, appErr.Message)
		return
	}
	h.logger.Error("execution handler error", "context", ctx, "error", err.Error())
	Fail(c, http.StatusInternalServerError, constants.CodeInternalError, constants.MsgInternalError)
}
