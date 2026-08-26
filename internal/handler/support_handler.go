package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gridpermit/internal/config"
	"gridpermit/internal/constants"
	"gridpermit/internal/dto"
	"gridpermit/internal/middleware"
	"gridpermit/internal/model"
	"gridpermit/internal/service"
	"gridpermit/internal/util"
	"log/slog"
	"net/http"
	"strconv"
)

// AuditLogHandler 审计日志 HTTP 处理器。
type AuditLogHandler struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewAuditLogHandler 构造审计日志处理器。
func NewAuditLogHandler(db *gorm.DB, logger *slog.Logger) *AuditLogHandler {
	return &AuditLogHandler{db: db, logger: logger}
}

// List 审计日志分页查询。
func (h *AuditLogHandler) List(c *gin.Context) {
	var q dto.PageQuery
	_ = c.ShouldBindQuery(&q)
	q.Normalize()
	var list []model.AuditLog
	var total int64
	if err := h.db.Model(&model.AuditLog{}).Count(&total).Error; err != nil {
		Fail(c, http.StatusInternalServerError, 50000, "服务器内部错误")
		return
	}
	if err := h.db.Order("id DESC").Offset((q.Page - 1) * q.PageSize).Limit(q.PageSize).Find(&list).Error; err != nil {
		Fail(c, http.StatusInternalServerError, 50000, "服务器内部错误")
		return
	}
	OK(c, pageResponse(list, total, q.Page, q.PageSize))
}

// OperatorCertificationHandler 人员资质 HTTP 处理器。
type OperatorCertificationHandler struct {
	svc    *service.OperatorCertificationService
	logger *slog.Logger
}

// NewOperatorCertificationHandler 构造人员资质处理器。
func NewOperatorCertificationHandler(svc *service.OperatorCertificationService, logger *slog.Logger) *OperatorCertificationHandler {
	return &OperatorCertificationHandler{svc: svc, logger: logger}
}

// List 资质列表。
func (h *OperatorCertificationHandler) List(c *gin.Context) {
	var q dto.PageQuery
	_ = c.ShouldBindQuery(&q)
	q.Normalize()
	expiring := c.Query("expiring") == "true"
	list, total, err := h.svc.List(q.Page, q.PageSize, c.Query("status"), expiring)
	if err != nil {
		h.wrapError(c, err, "OperatorCertification list failed")
		return
	}
	OK(c, pageResponse(list, total, q.Page, q.PageSize))
}

// ListByUser 某用户资质。
func (h *OperatorCertificationHandler) ListByUser(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Query("user_id"), 10, 64)
	if err != nil || userID == 0 {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "OperatorCertification list by user: invalid user_id")
		return
	}
	role := middleware.GetRole(c)
	if userID != middleware.GetUserID(c) && role != constants.RoleAdmin && role != constants.RoleSafetyManager {
		Fail(c, http.StatusForbidden, constants.CodeForbidden, "只能查看本人资质")
		return
	}
	list, err := h.svc.ListByUser(userID)
	if err != nil {
		h.wrapError(c, err, "OperatorCertification list by user failed")
		return
	}
	OK(c, list)
}

// Submit 提交资质。
func (h *OperatorCertificationHandler) Submit(c *gin.Context) {
	var req dto.CertSubmitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "OperatorCertification submit: "+err.Error())
		return
	}
	cert, err := h.svc.Submit(middleware.GetUserID(c), middleware.GetRole(c), req.UserID, req.CertType, req.CertNo, req.IssueOrg, req.IssueDate, req.ValidUntil, req.CertPhotoURL)
	if err != nil {
		h.wrapError(c, err, "OperatorCertification submit failed")
		return
	}
	OKWithMessage(c, constants.MsgCertSubmitted, cert)
}

// Review 审核资质。
func (h *OperatorCertificationHandler) Review(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "OperatorCertification[id] review: invalid id")
		return
	}
	var req dto.PermitReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "OperatorCertification[id="+strconv.FormatUint(id, 10)+"] review: "+err.Error())
		return
	}
	cert, err := h.svc.Review(id, middleware.GetUserID(c), req.Status)
	if err != nil {
		h.wrapError(c, err, "OperatorCertification review failed")
		return
	}
	OKWithMessage(c, constants.MsgPermitReviewed, cert)
}

func (h *OperatorCertificationHandler) wrapError(c *gin.Context, err error, ctx string) {
	var appErr *util.AppError
	if errors.As(err, &appErr) {
		c.Set("audit_detail", appErr.Message)
		h.logger.Warn("cert handler error", "context", ctx, "error", appErr.Error())
		Fail(c, appErrorStatus(appErr.Code), appErr.Code, appErr.Message)
		return
	}
	h.logger.Error("cert handler error", "context", ctx, "error", err.Error())
	Fail(c, http.StatusInternalServerError, constants.CodeInternalError, constants.MsgInternalError)
}

// OK 统一成功响应。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"code": constants.CodeOK, "message": constants.MsgOK, "data": data})
}

// OKWithMessage 成功响应并携带自定义文案。
func OKWithMessage(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, gin.H{"code": constants.CodeOK, "message": message, "data": data})
}

// Fail 输出错误响应。
func Fail(c *gin.Context, status int, code int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"code": code, "message": message, "data": nil})
}

// pageResponse 分页响应结构。
func pageResponse(list any, total int64, page, pageSize int) gin.H {
	return gin.H{"list": list, "total": total, "page": page, "page_size": pageSize}
}

// appErrorStatus 错误码 -> HTTP 状态码。
func appErrorStatus(code int) int {
	switch code {
	case constants.CodeUnauthorized, constants.CodeInvalidCredentials:
		return http.StatusUnauthorized
	case constants.CodeForbidden:
		return http.StatusForbidden
	case constants.CodeNotFound:
		return http.StatusNotFound
	case constants.CodeConflict, constants.CodeExecutionStatusConflict:
		return http.StatusConflict
	case constants.CodeValidationFailed:
		return http.StatusUnprocessableEntity
	case constants.CodeTooManyRequests:
		return http.StatusTooManyRequests
	default:
		return http.StatusBadRequest
	}
}

// UploadHandler 图片上传处理器。
type UploadHandler struct {
	cfg    *config.Config
	logger *slog.Logger
}

// NewUploadHandler 构造上传处理器。
func NewUploadHandler(cfg *config.Config, logger *slog.Logger) *UploadHandler {
	return &UploadHandler{cfg: cfg, logger: logger}
}

// UploadImage 上传图片。
func (h *UploadHandler) UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "Upload image: missing file")
		return
	}
	url, err := util.SaveUploadedImage(h.cfg.UploadDir, h.cfg.UploadMaxMB, file)
	if err != nil {
		h.logger.Error(constants.LogUploadImageFailed, "error", err.Error())
		Fail(c, http.StatusBadRequest, constants.CodeBadRequest, "Upload image failed: "+err.Error())
		return
	}
	h.logger.Info(constants.LogUploadImageSuccess, "url", url)
	OK(c, gin.H{"url": url})
}
