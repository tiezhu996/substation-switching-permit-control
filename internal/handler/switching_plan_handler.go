package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"gridpermit/internal/constants"
	"gridpermit/internal/dto"
	"gridpermit/internal/middleware"
	"gridpermit/internal/model"
	"gridpermit/internal/service"
	"gridpermit/internal/util"

	"github.com/gin-gonic/gin"
)

// SwitchingPlanHandler 倒闸计划 HTTP 处理器。
type SwitchingPlanHandler struct {
	svc    *service.SwitchingPlanService
	logger *slog.Logger
}

// NewSwitchingPlanHandler 构造倒闸计划处理器。
func NewSwitchingPlanHandler(svc *service.SwitchingPlanService, logger *slog.Logger) *SwitchingPlanHandler {
	return &SwitchingPlanHandler{svc: svc, logger: logger}
}

// List 计划计划列表。
func (h *SwitchingPlanHandler) List(c *gin.Context) {
	var q dto.PageQuery
	_ = c.ShouldBindQuery(&q)
	q.Normalize()
	list, total, err := h.svc.List(q.Page, q.PageSize, c.Query("status"))
	if err != nil {
		h.wrapError(c, err, "SwitchingPlan list failed")
		return
	}
	OK(c, pageResponse(list, total, q.Page, q.PageSize))
}

// Get 计划详情。
func (h *SwitchingPlanHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "SwitchingPlan[id] get: invalid id")
		return
	}
	ins, items, err := h.svc.GetWithItems(id)
	if err != nil {
		h.wrapError(c, err, "SwitchingPlan get failed")
		return
	}
	transitions, err := h.svc.GetTransitions(id)
	if err != nil {
		h.wrapError(c, err, "SwitchingPlan transitions failed")
		return
	}
	OK(c, gin.H{"plan": ins, "items": items, "transitions": transitions})
}

// Create 创建计划计划。
func (h *SwitchingPlanHandler) Create(c *gin.Context) {
	var req dto.PlanCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "SwitchingPlan create: "+err.Error())
		return
	}
	items := make([]model.PermitStep, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, model.PermitStep{ItemName: it.ItemName, Passed: it.Passed, Remark: it.Remark, PhotoURL: it.PhotoURL})
	}
	ins, err := h.svc.Create(middleware.GetUserID(c), req.SubstationID, c.GetString("request_id"),
		req.Name, req.PlanType, req.RiskLevel, req.Area, req.PlanDate, req.InspectorID, items)
	if err != nil {
		h.wrapError(c, err, "SwitchingPlan[name="+req.Name+"] create failed")
		return
	}
	OK(c, ins)
}

// SubmitReview sends a creator-owned draft to peer review.
func (h *SwitchingPlanHandler) SubmitReview(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "SwitchingPlan[id] submit: invalid id")
		return
	}
	ins, err := h.svc.SubmitReview(id, middleware.GetUserID(c), c.GetString("request_id"))
	if err != nil {
		h.wrapError(c, err, "SwitchingPlan submit failed")
		return
	}
	OK(c, ins)
}

// Review applies the reviewer decision under the two-person rule.
func (h *SwitchingPlanHandler) Review(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "SwitchingPlan[id] review: invalid id")
		return
	}
	var req dto.PlanReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "SwitchingPlan review: "+err.Error())
		return
	}
	ins, err := h.svc.Review(id, middleware.GetUserID(c), req.Decision, req.Comment, c.GetString("request_id"))
	if err != nil {
		h.wrapError(c, err, "SwitchingPlan review failed")
		return
	}
	OK(c, ins)
}

// Start enters execution after approval.
func (h *SwitchingPlanHandler) Start(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "SwitchingPlan[id] start: invalid id")
		return
	}
	ins, err := h.svc.Start(id, middleware.GetUserID(c), c.GetString("request_id"))
	if err != nil {
		h.wrapError(c, err, "SwitchingPlan start failed")
		return
	}
	OK(c, ins)
}

// Report 计划报告。
func (h *SwitchingPlanHandler) Report(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "SwitchingPlan[id] report: invalid id")
		return
	}
	ins, items, err := h.svc.Report(id)
	if err != nil {
		h.wrapError(c, err, "SwitchingPlan report failed")
		return
	}
	OK(c, gin.H{"plan": ins, "items": items})
}

func (h *SwitchingPlanHandler) wrapError(c *gin.Context, err error, ctx string) {
	var appErr *util.AppError
	if errors.As(err, &appErr) {
		c.Set("audit_detail", appErr.Message)
		h.logger.Warn("plan handler error", "context", ctx, "error", appErr.Error())
		Fail(c, appErrorStatus(appErr.Code), appErr.Code, appErr.Message)
		return
	}
	h.logger.Error("plan handler error", "context", ctx, "error", err.Error())
	Fail(c, http.StatusInternalServerError, constants.CodeInternalError, constants.MsgInternalError)
}
