package model

import "time"

// SwitchingPlan 倒闸计划实体。
type SwitchingPlan struct {
	ID            uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	SubstationID  uint64     `gorm:"index" json:"substation_id"`
	Version       int        `gorm:"not null;default:1" json:"version"`
	RiskLevel     string     `gorm:"size:20;default:medium" json:"risk_level"`
	ReviewerIDs   JSONList   `gorm:"type:json" json:"reviewer_ids"`
	RequestID     string     `gorm:"size:64;index" json:"request_id"`
	CreatedBy     uint64     `gorm:"not null;index" json:"created_by"`
	SubmittedBy   uint64     `gorm:"index" json:"submitted_by"`
	ReviewedBy    uint64     `gorm:"index" json:"reviewed_by"`
	ReviewComment string     `gorm:"size:500" json:"review_comment"`
	SubmittedAt   *time.Time `json:"submitted_at"`
	ApprovedAt    *time.Time `json:"approved_at"`
	Name          string     `gorm:"size:200;not null" json:"name"`
	PlanType      string     `gorm:"size:30;not null;default:routine" json:"plan_type"`
	Area          string     `gorm:"size:100;not null;default:''" json:"area"`
	PlanDate      time.Time  `json:"plan_date"`
	InspectorID   uint64     `gorm:"not null" json:"inspector_id"`
	TotalScore    int        `gorm:"not null;default:0" json:"total_score"`
	Status        string     `gorm:"size:30;not null;default:draft;index" json:"status"`
	IssueCount    int        `gorm:"not null;default:0" json:"issue_count"`
	PassedCount   int        `gorm:"not null;default:0" json:"passed_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// TableName 指定表名。
func (SwitchingPlan) TableName() string { return "switching_plans" }
