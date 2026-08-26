package model

import "time"

// ExecutionAck 安全事件实体。
type ExecutionAck struct {
	ID                    uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PlanID                uint64     `gorm:"not null;uniqueIndex:uk_ack_plan_step" json:"plan_id"`
	StepID                uint64     `gorm:"not null;uniqueIndex:uk_ack_plan_step" json:"step_id"`
	OperatorID            uint64     `gorm:"index" json:"operator_id"`
	Result                string     `gorm:"size:30;default:acknowledged" json:"result"`
	AbnormalDetail        string     `gorm:"type:text" json:"abnormal_detail"`
	RequestID             string     `gorm:"size:64;index" json:"request_id"`
	Title                 string     `gorm:"size:200;not null" json:"title"`
	Description           string     `gorm:"type:text" json:"description"`
	OccurredAt            time.Time  `json:"occurred_at"`
	SiteID                string     `gorm:"size:50;not null;default:''" json:"site_id"`
	Area                  string     `gorm:"size:100;not null;default:''" json:"area"`
	SeverityLevel         string     `gorm:"size:30;not null;default:minor;index" json:"severity_level"`
	Category              string     `gorm:"size:50;not null;default:其他" json:"category"`
	InvolvedUserIDs       JSONList   `gorm:"type:json" json:"involved_user_ids"`
	PhotoURLs             JSONList   `gorm:"type:json" json:"photo_urls"`
	Status                string     `gorm:"size:30;not null;default:reported;index" json:"status"`
	RectificationMeasures string     `gorm:"type:text" json:"rectification_measures"`
	RectificationDeadline *time.Time `json:"rectification_deadline"`
	ReporterID            uint64     `gorm:"not null" json:"reporter_id"`
	CreatedAt             time.Time  `json:"created_at"`
}

// TableName 指定表名。
func (ExecutionAck) TableName() string { return "execution_acks" }
