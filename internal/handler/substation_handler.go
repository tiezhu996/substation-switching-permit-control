package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"gridpermit/internal/constants"
	"gridpermit/internal/dto"
	"gridpermit/internal/service"
	"gridpermit/internal/util"

	"github.com/gin-gonic/gin"
)

// SubstationHandler 变电站管理 HTTP 处理器。
type SubstationHandler struct {
	svc    *service.SubstationService
	logger *slog.Logger
}

// NewSubstationHandler 构造变电站管理处理器。
func NewSubstationHandler(svc *service.SubstationService, logger *slog.Logger) *SubstationHandler {
	return &SubstationHandler{svc: svc, logger: logger}
}

// List 站点列表。
func (h *SubstationHandler) List(c *gin.Context) {
	var q dto.PageQuery
	_ = c.ShouldBindQuery(&q)
	q.Normalize()
	list, total, err := h.svc.List(q.Page, q.PageSize, c.Query("operational_state"))
	if err != nil {
		h.wrapError(c, err, "Substation list failed")
		return
	}
	OK(c, pageResponse(list, total, q.Page, q.PageSize))
}

// Get 站点详情。
func (h *SubstationHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "Substation[id] get: invalid id")
		return
	}
	t, err := h.svc.Get(id)
	if err != nil {
		h.wrapError(c, err, "Substation get failed")
		return
	}
	OK(c, t)
}

// Create 创建站点。
func (h *SubstationHandler) Create(c *gin.Context) {
	var req dto.SubstationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "Substation create: "+err.Error())
		return
	}
	t, err := h.svc.Create(req.Code, req.Name, req.VoltageLevel, req.Bay, req.OperationalState)
	if err != nil {
		h.wrapError(c, err, "Substation[code="+req.Code+"] create failed")
		return
	}
	OK(c, t)
}

// Record 记录成绩。
func (h *SubstationHandler) Record(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "Substation[id] record: invalid id")
		return
	}
	var req dto.SubstationRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "Substation[id="+strconv.FormatUint(id, 10)+"] record: "+err.Error())
		return
	}
	t, err := h.svc.Record(id, req.ParticipantIDs, req.PassRate)
	if err != nil {
		h.wrapError(c, err, "Substation record failed")
		return
	}
	OK(c, t)
}

func (h *SubstationHandler) wrapError(c *gin.Context, err error, ctx string) {
	var appErr *util.AppError
	if errors.As(err, &appErr) {
		c.Set("audit_detail", appErr.Message)
		h.logger.Warn("substation handler error", "context", ctx, "error", appErr.Error())
		Fail(c, appErrorStatus(appErr.Code), appErr.Code, appErr.Message)
		return
	}
	h.logger.Error("substation handler error", "context", ctx, "error", err.Error())
	Fail(c, http.StatusInternalServerError, constants.CodeInternalError, constants.MsgInternalError)
}
