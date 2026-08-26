package model

import "time"

// PermitStep 许可步骤实体。
type PermitStep struct {
	ID               uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PlanID           uint64     `gorm:"not null;index" json:"plan_id"`
	Sequence         int        `gorm:"not null;default:1" json:"sequence"`
	ItemName         string     `gorm:"size:200;not null" json:"item_name"`
	PrerequisiteStep *uint64    `gorm:"column:prerequisite_step_id;index" json:"prerequisite_step_id"`
	Status           string     `gorm:"size:30;not null;default:blocked;index" json:"status"`
	Passed           bool       `gorm:"not null;default:false" json:"passed"`
	Remark           string     `gorm:"size:255;not null;default:''" json:"remark"`
	PhotoURL         string     `gorm:"size:255;not null;default:''" json:"photo_url"`
	AcknowledgedBy   uint64     `gorm:"index" json:"acknowledged_by"`
	AcknowledgedAt   *time.Time `json:"acknowledged_at"`
}

// TableName 指定表名。
func (PermitStep) TableName() string { return "permit_steps" }

// StepTransition is an append-only record of every permit-step state change.
type StepTransition struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PlanID     uint64    `gorm:"not null;index" json:"plan_id"`
	StepID     uint64    `gorm:"not null;index" json:"step_id"`
	FromStatus string    `gorm:"size:30;not null" json:"from_status"`
	ToStatus   string    `gorm:"size:30;not null" json:"to_status"`
	ActorID    uint64    `gorm:"not null;index" json:"actor_id"`
	RequestID  string    `gorm:"size:64;not null;index" json:"request_id"`
	Detail     string    `gorm:"size:500" json:"detail"`
	CreatedAt  time.Time `gorm:"not null" json:"created_at"`
}

func (StepTransition) TableName() string { return "step_transitions" }
