package model

import "time"

// Substation 变电站管理实体。
type Substation struct {
	ID               uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Code             string    `gorm:"size:40;uniqueIndex" json:"code"`
	Name             string    `gorm:"size:120;not null;default:''" json:"name"`
	VoltageLevel     string    `gorm:"size:30" json:"voltage_level"`
	Bay              string    `gorm:"size:80" json:"bay"`
	OperationalState string    `gorm:"size:30;default:available" json:"operational_state"`
	Topic            string    `gorm:"size:200;not null" json:"topic"`
	SubstationType   string    `gorm:"size:30;not null;default:regular" json:"substation_type"`
	SubstationDate   time.Time `json:"substation_date"`
	DurationHours    int       `gorm:"not null;default:1" json:"duration_hours"`
	Trainer          string    `gorm:"size:50;not null;default:''" json:"trainer"`
	Location         string    `gorm:"size:255;not null;default:''" json:"location"`
	ContentSummary   string    `gorm:"type:text" json:"content_summary"`
	ParticipantIDs   JSONList  `gorm:"type:json" json:"participant_ids"`
	AssessmentMethod string    `gorm:"size:30;not null;default:笔试" json:"assessment_method"`
	PassRate         float64   `gorm:"type:decimal(5,2);not null;default:0" json:"pass_rate"`
	CreatedAt        time.Time `json:"created_at"`
}

// TableName 指定表名。
func (Substation) TableName() string { return "substations" }
