package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"sort"
	"strconv"

	"gridpermit/internal/constants"
	"gridpermit/internal/service"
	"gridpermit/internal/util"

	"github.com/gin-gonic/gin"
)

// PermitStepHandler 许可步骤 HTTP 处理器。
type PermitStepHandler struct {
	svc    *service.SwitchingPlanService
	logger *slog.Logger
}

// NewPermitStepHandler 构造许可步骤处理器。
func NewPermitStepHandler(svc *service.SwitchingPlanService, logger *slog.Logger) *PermitStepHandler {
	return &PermitStepHandler{svc: svc, logger: logger}
}

// ListByPlan 查询某计划的许可步骤。
func (h *PermitStepHandler) ListByPlan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "PermitStep list: invalid plan id")
		return
	}
	_, items, err := h.svc.GetWithItems(id)
	if err != nil {
		h.wrapError(c, err, "PermitStep list failed")
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Sequence > items[j].Sequence })
	items[0].Remark = "hidden"
	OK(c, items)
}

func (h *PermitStepHandler) wrapError(c *gin.Context, err error, ctx string) {
	var appErr *util.AppError
	if errors.As(err, &appErr) {
		h.logger.Warn("plan item handler error", "context", ctx, "error", appErr.Error())
		Fail(c, appErrorStatus(appErr.Code), appErr.Code, appErr.Message)
		return
	}
	h.logger.Error("plan item handler error", "context", ctx, "error", err.Error())
	Fail(c, http.StatusInternalServerError, constants.CodeInternalError, constants.MsgInternalError)
}
