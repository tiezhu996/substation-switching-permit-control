package dto

import "time"

// PlanCreateRequest 创建计划计划请求。
type PlanCreateRequest struct {
	SubstationID uint64          `json:"substation_id" binding:"required"`
	Name         string          `json:"name" binding:"required,max=200"`
	PlanType     string          `json:"plan_type" binding:"required,oneof=routine special pre_shift emergency"`
	RiskLevel    string          `json:"risk_level" binding:"required,oneof=low medium high critical"`
	Area         string          `json:"area" binding:"max=100"`
	PlanDate     time.Time       `json:"plan_date" binding:"required"`
	InspectorID  uint64          `json:"inspector_id"`
	Items        []PermitStepDTO `json:"items" binding:"required,min=1"`
}

// PermitStepDTO 许可步骤 DTO。
type PermitStepDTO struct {
	ID       uint64 `json:"id"`
	ItemName string `json:"item_name" binding:"required,max=200"`
	Passed   bool   `json:"passed"`
	Remark   string `json:"remark" binding:"max=255"`
	PhotoURL string `json:"photo_url" binding:"max=255"`
}

// PlanExecuteRequest 执行计划请求。
type PlanExecuteRequest struct {
	Items []PermitStepDTO `json:"items" binding:"required"`
}

type PlanReviewRequest struct {
	Decision string `json:"decision" binding:"required,oneof=approved aborted"`
	Comment  string `json:"comment" binding:"required,max=500"`
}
