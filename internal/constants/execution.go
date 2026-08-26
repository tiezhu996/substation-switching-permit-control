package constants

// SeverityLevel 严重等级枚举。
const (
	SeverityNearMiss = "near_miss"
	SeverityMinor    = "minor"
	SeverityModerate = "moderate"
	SeverityMajor    = "major"
	SeverityFatal    = "fatal"
)

// SeverityValues 全部严重等级值。
var SeverityValues = []string{SeverityNearMiss, SeverityMinor, SeverityModerate, SeverityMajor, SeverityFatal}

// ExecutionStatus 事件状态枚举。
const (
	ExecutionReported      = "reported"
	ExecutionInvestigating = "investigating"
	ExecutionResolved      = "resolved"
	ExecutionClosed        = "closed"
)

// ExecutionStatusValues 全部事件状态值。
var ExecutionStatusValues = []string{ExecutionReported, ExecutionInvestigating, ExecutionResolved, ExecutionClosed}

// PlanStatus is shared with frontend/src/constants/plan.ts.
const (
	PlanDraft     = "draft"
	PlanReview    = "review"
	PlanApproved  = "approved"
	PlanExecuting = "executing"
	PlanCompleted = "completed"
	PlanAborted   = "aborted"
)

var PlanStatusValues = []string{PlanDraft, PlanReview, PlanApproved, PlanExecuting, PlanCompleted, PlanAborted}

// StepStatus models prerequisite and acknowledgement progress.
const (
	StepBlocked      = "blocked"
	StepReady        = "ready"
	StepAcknowledged = "acknowledged"
	StepFailed       = "failed"
)

var StepStatusValues = []string{StepBlocked, StepReady, StepAcknowledged, StepFailed}

// PlanType 计划类型枚举。
const (
	PlanRoutine   = "routine"
	PlanSpecial   = "special"
	PlanPreShift  = "pre_shift"
	PlanEmergency = "emergency"
)

// SubstationType 站点类型枚举。
const (
	SubstationInduction = "induction"
	SubstationRegular   = "regular"
	SubstationSpecial   = "special"
	SubstationEmergency = "emergency"
)

// CertStatus 资质状态枚举。
const (
	CertPending  = "pending"
	CertApproved = "approved"
	CertRejected = "rejected"
	CertExpired  = "expired"
)

// IsValidSeverity 校验严重等级。
func IsValidSeverity(s string) bool {
	for _, v := range SeverityValues {
		if v == s {
			return true
		}
	}
	return false
}

// IsValidExecutionStatus 校验事件状态。
func IsValidExecutionStatus(s string) bool {
	for _, v := range ExecutionStatusValues {
		if v == s {
			return true
		}
	}
	return false
}

// ExecutionCategories 事件分类。
var ExecutionCategories = []string{"坠落", "触电", "物体打击", "坍塌", "机械伤害", "其他"}
