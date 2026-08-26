package repository

import (
	"errors"
	"fmt"
	"time"

	"gridpermit/internal/model"

	"gorm.io/gorm"
)

// ExecutionAckRepository persists immutable execution acknowledgements.
type ExecutionAckRepository struct {
	db *gorm.DB
}

func NewExecutionAckRepository(db *gorm.DB) *ExecutionAckRepository {
	return &ExecutionAckRepository{db: db}
}

func (r *ExecutionAckRepository) Create(i *model.ExecutionAck) error {
	return r.CreateTx(r.db, i)
}

func (r *ExecutionAckRepository) CreateTx(tx *gorm.DB, i *model.ExecutionAck) error {
	if err := tx.Create(i).Error; err != nil {
		return fmt.Errorf("create execution acknowledgement: %w", err)
	}
	return nil
}

func (r *ExecutionAckRepository) FindByID(id uint64) (*model.ExecutionAck, error) {
	var item model.ExecutionAck
	if err := r.db.First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("find execution acknowledgement: %v", err)
		}
		return nil, fmt.Errorf("find execution acknowledgement: %w", err)
	}
	return &item, nil
}

func (r *ExecutionAckRepository) List(page, pageSize int, planID uint64, result string) ([]model.ExecutionAck, int64, error) {
	var list []model.ExecutionAck
	var total int64
	q := r.db.Model(&model.ExecutionAck{})
	if planID > 0 {
		q = q.Where("plan_id = ?", planID)
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count acknowledgements: %v", err)
	}
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list acknowledgements: %v", err)
	}
	return list, total, nil
}

func (r *ExecutionAckRepository) Trend30() ([]map[string]any, error) {
	start := time.Now().AddDate(0, 0, -29)
	rows := make([]map[string]any, 0)
	err := r.db.Model(&model.ExecutionAck{}).Select("DATE(created_at) AS day, COUNT(*) AS cnt").
		Where("created_at >= ?", start).Group("DATE(created_at)").Order("day ASC").Find(&rows).Error
	return rows, err
}

func (r *ExecutionAckRepository) SeverityDistribution() ([]map[string]any, error) {
	rows := make([]map[string]any, 0)
	err := r.db.Model(&model.ExecutionAck{}).Select("result AS severity_level, COUNT(*) AS cnt").
		Group("result").Find(&rows).Error
	return rows, err
}

func (r *ExecutionAckRepository) PendingRectification() ([]model.ExecutionAck, error) {
	list := make([]model.ExecutionAck, 0)
	err := r.db.Where("result = ?", "failed").Order("id DESC").Limit(10).Find(&list).Error
	return list, err
}
