package util

import (
	"fmt"
	"gridpermit/internal/constants"
	"time"
)

// AppError 业务错误。
type AppError struct {
	Code    int
	Message string
}

// Error 实现 error 接口。
func (e *AppError) Error() string {
	return fmt.Sprintf("code=%d message=%s", e.Code, e.Message)
}

// NewAppError 构造业务错误。
func NewAppError(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Wrap 包装错误。
func Wrap(err error, format string, args ...any) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}

// FormatDateTime 格式化日期时间。
func FormatDateTime(t time.Time) string {
	return t.Format("2006-01-02 15:04")
}

// FormatDate 格式化日期。
func FormatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// SeverityText 严重等级文本。
func SeverityText(level string) string {
	switch level {
	case constants.SeverityNearMiss:
		return "未遂"
	case constants.SeverityMinor:
		return "轻微"
	case constants.SeverityModerate:
		return "一般"
	case constants.SeverityMajor:
		return "较大"
	case constants.SeverityFatal:
		return "重大"
	default:
		return level
	}
}

// ExecutionStatusText 事件状态文本。
func ExecutionStatusText(s string) string {
	switch s {
	case constants.ExecutionReported:
		return "已上报"
	case constants.ExecutionInvestigating:
		return "调查中"
	case constants.ExecutionResolved:
		return "已整改"
	case constants.ExecutionClosed:
		return "已关闭"
	default:
		return s
	}
}

// PlanStatusText 计划状态文本。
func PlanStatusText(s string) string {
	switch s {
	case constants.PlanDraft:
		return "草稿"
	case constants.PlanReview:
		return "复核中"
	case constants.PlanApproved:
		return "已批准"
	case constants.PlanExecuting:
		return "执行中"
	case constants.PlanCompleted:
		return "已完成"
	case constants.PlanAborted:
		return "已中止"
	default:
		return s
	}
}

// SubstationTypeText 站点类型文本。
func SubstationTypeText(t string) string {
	switch t {
	case constants.SubstationInduction:
		return "入场教育"
	case constants.SubstationRegular:
		return "常规站点"
	case constants.SubstationSpecial:
		return "专项站点"
	case constants.SubstationEmergency:
		return "应急演练"
	default:
		return t
	}
}

// CertStatusText 资质状态文本。
func CertStatusText(s string) string {
	switch s {
	case constants.CertPending:
		return "待审核"
	case constants.CertApproved:
		return "已通过"
	case constants.CertRejected:
		return "已拒绝"
	case constants.CertExpired:
		return "已过期"
	default:
		return s
	}
}

// UserRoleText 角色文本。
func UserRoleText(r string) string {
	switch r {
	case constants.RoleAdmin:
		return "管理员"
	case constants.RoleSafetyManager:
		return "安全管理员"
	case constants.RoleInspector:
		return "监理"
	case constants.RoleWorker:
		return "操作员"
	default:
		return r
	}
}

// FormatScore 格式化分数文本。
func FormatScore(score int) string {
	return fmt.Sprintf("%d 分", score)
}
