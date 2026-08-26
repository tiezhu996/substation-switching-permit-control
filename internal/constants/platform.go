package constants

// 统一错误码。
const (
	CodeOK                      = 0
	CodeBadRequest              = 40000
	CodeUnauthorized            = 40100
	CodeForbidden               = 40300
	CodeNotFound                = 40400
	CodeConflict                = 40900
	CodeTooManyRequests         = 42900
	CodeValidationFailed        = 42200
	CodeInternalError           = 50000
	CodeUserExists              = 40001
	CodeInvalidCredentials      = 40101
	CodeExecutionStatusConflict = 40901
	CodeUploadTooLarge          = 41300
	CodeUnsupportedType         = 41500
)

// 日志模板集中管理。
const (
	LogUserLoginSuccess            = "user login success"
	LogUserLoginFailed             = "user login failed"
	LogUserRegisterSuccess         = "user register success"
	LogUserProfileUpdate           = "user profile update"
	LogExecutionReportStart        = "execution report start"
	LogExecutionReportSuccess      = "execution report success"
	LogExecutionReportFailed       = "execution report failed"
	LogExecutionAssignSuccess      = "execution assign success"
	LogExecutionRectifySuccess     = "execution rectify success"
	LogExecutionCloseSuccess       = "execution close success"
	LogExecutionStatusChangeFailed = "execution status change failed"
	LogPlanCreateSuccess           = "plan create success"
	LogPlanExecuteSuccess          = "plan execute success"
	LogPlanExecuteFailed           = "plan execute failed"
	LogPlanReport                  = "plan report"
	LogSubstationCreateSuccess     = "substation create success"
	LogSubstationSignupSuccess     = "substation signup success"
	LogSubstationRecordSuccess     = "substation record success"
	LogCertSubmitSuccess           = "cert submit success"
	LogPermitReviewSuccess         = "cert review success"
	LogPermitReviewFailed          = "cert review failed"
	LogCertExpiryWarning           = "cert expiry warning"
	LogDashboardStats              = "dashboard stats"
	LogAuditWriteFailed            = "audit log write failed"
	LogUploadImageSuccess          = "upload image success"
	LogUploadImageFailed           = "upload image failed"
	LogRateLimitHit                = "rate limit hit"
	LogNotificationCreate          = "notification create"
)

// messages.go 同时承载前端提示文案、后端返回文案与日志文案。
const (
	MsgOK                  = "ok"
	MsgUnauthorized        = "未登录或登录已过期"
	MsgForbidden           = "没有权限执行该操作"
	MsgNotFound            = "资源不存在"
	MsgTooManyRequests     = "请求过于频繁，请稍后再试"
	MsgInternalError       = "服务器内部错误"
	MsgPhoneExists         = "手机号已注册"
	MsgInvalidCredentials  = "手机号或密码错误"
	MsgExecutionReported   = "事件上报成功"
	MsgExecutionClosed     = "事件已关闭"
	MsgPlanCompleted       = "计划已完成"
	MsgCertSubmitted       = "资质提交成功"
	MsgPermitReviewed      = "审核完成"
	MsgUploadTooLarge      = "上传文件过大"
	MsgUnsupportedFileType = "不支持的文件类型"
	MsgLoginSuccess        = "登录成功"
)

// UserRole 用户角色枚举。
const (
	RoleAdmin         = "admin"
	RoleSafetyManager = "safety_manager"
	RoleInspector     = "inspector"
	RoleWorker        = "worker"
)

// UserRoleValues 全部角色值。
var UserRoleValues = []string{RoleAdmin, RoleSafetyManager, RoleInspector, RoleWorker}
