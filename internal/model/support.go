package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// AuditLog 审计日志实体。
type AuditLog struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	OperatorID   uint64    `gorm:"not null;default:0" json:"operator_id"`
	OperatorName string    `gorm:"size:50;not null;default:''" json:"operator_name"`
	Action       string    `gorm:"size:50;not null" json:"action"`
	EntityType   string    `gorm:"size:50;not null" json:"entity_type"`
	EntityID     string    `gorm:"size:50;not null;default:''" json:"entity_id"`
	Detail       string    `gorm:"type:text" json:"detail"`
	IP           string    `gorm:"size:50;not null;default:''" json:"ip"`
	RequestID    string    `gorm:"size:64;not null;default:'';index" json:"request_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName 指定表名。
func (AuditLog) TableName() string { return "audit_logs" }

// JSONList 字符串列表 JSON 类型，兼容 MySQL JSON 列。
type JSONList []string

// Value 实现 driver.Valuer。
func (j JSONList) Value() (driver.Value, error) {
	if j == nil {
		return "[]", nil
	}
	return json.Marshal(j)
}

// Scan 实现 sql.Scanner。
func (j *JSONList) Scan(v any) error {
	if v == nil {
		*j = JSONList{}
		return nil
	}
	var b []byte
	switch x := v.(type) {
	case []byte:
		b = x
	case string:
		b = []byte(x)
	default:
		return errors.New("invalid json bytes")
	}
	return json.Unmarshal(b, j)
}

// OperatorCertification 人员资质实体。
type OperatorCertification struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64     `gorm:"not null;index" json:"user_id"`
	CertType     string     `gorm:"size:50;not null;default:''" json:"cert_type"`
	CertNo       string     `gorm:"size:50;not null;uniqueIndex" json:"cert_no"`
	IssueOrg     string     `gorm:"size:100;not null;default:''" json:"issue_org"`
	IssueDate    *time.Time `json:"issue_date"`
	ValidUntil   *time.Time `json:"valid_until"`
	CertPhotoURL string     `gorm:"size:255;not null;default:''" json:"cert_photo_url"`
	Status       string     `gorm:"size:30;not null;default:pending;index" json:"status"`
	ReviewedBy   uint64     `gorm:"not null;default:0" json:"reviewed_by"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

// TableName 指定表名。
func (OperatorCertification) TableName() string { return "operator_certifications" }

// User 用户实体。
type User struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Phone        string    `gorm:"size:20;uniqueIndex;not null" json:"phone"`
	PasswordHash string    `gorm:"size:100;not null" json:"-"`
	Name         string    `gorm:"size:50;not null;default:''" json:"name"`
	Avatar       string    `gorm:"size:255;not null;default:''" json:"avatar"`
	Role         string    `gorm:"size:30;not null;default:worker" json:"role"`
	Active       bool      `gorm:"not null;default:true;index" json:"active"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName 指定表名。
func (User) TableName() string { return "users" }
