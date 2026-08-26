package dto

import (
	"time"
)

// PageQuery 分页查询参数。
type PageQuery struct {
	Page     int `form:"page" binding:"omitempty,min=1"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=200"`
}

// Normalize 归一化分页参数。
func (p *PageQuery) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = 10
	}
}

// RegisterRequest 注册请求。
type RegisterRequest struct {
	Phone    string `json:"phone" binding:"required,max=20"`
	Password string `json:"password" binding:"required,min=6,max=72"`
	Name     string `json:"name" binding:"max=50"`
}

// LoginRequest 登录请求。
type LoginRequest struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应。
type LoginResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

// UpdateProfileRequest 修改资料请求。
type UpdateProfileRequest struct {
	Name   string `json:"name" binding:"max=50"`
	Avatar string `json:"avatar" binding:"max=255"`
}

// CertSubmitRequest 提交资质请求。
type CertSubmitRequest struct {
	UserID       uint64     `json:"user_id" binding:"required"`
	CertType     string     `json:"cert_type" binding:"required,max=50"`
	CertNo       string     `json:"cert_no" binding:"required,max=50"`
	IssueOrg     string     `json:"issue_org" binding:"required,max=100"`
	IssueDate    *time.Time `json:"issue_date" binding:"required"`
	ValidUntil   *time.Time `json:"valid_until" binding:"required"`
	CertPhotoURL string     `json:"cert_photo_url" binding:"max=255"`
}

// PermitReviewRequest 审核资质请求。
type PermitReviewRequest struct {
	Status string `json:"status" binding:"required,oneof=approved rejected"`
}
