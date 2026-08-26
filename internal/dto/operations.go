package dto

import (
	"time"
)

// ExecutionReportRequest records one irreversible permit-step acknowledgement.
type ExecutionReportRequest struct {
	PlanID         uint64 `json:"plan_id" binding:"required"`
	StepID         uint64 `json:"step_id" binding:"required"`
	Result         string `json:"result" binding:"required,oneof=acknowledged failed"`
	AbnormalDetail string `json:"abnormal_detail" binding:"max=1000"`
}

// RectificationRequest 整改请求。
type RectificationRequest struct {
	Measures string     `json:"measures" binding:"required"`
	Deadline *time.Time `json:"deadline"`
}

// SubstationCreateRequest creates a real substation/bay topology record.
type SubstationCreateRequest struct {
	Code             string `json:"code" binding:"required,max=40"`
	Name             string `json:"name" binding:"required,max=120"`
	VoltageLevel     string `json:"voltage_level" binding:"required,max=30"`
	Bay              string `json:"bay" binding:"required,max=80"`
	OperationalState string `json:"operational_state" binding:"required,oneof=available maintenance isolated"`
}

// SubstationRecordRequest 记录成绩请求。
type SubstationRecordRequest struct {
	ParticipantIDs []string `json:"participant_ids"`
	PassRate       float64  `json:"pass_rate" binding:"min=0,max=100"`
}
