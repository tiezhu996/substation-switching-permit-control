package repository

import (
	"errors"
	"fmt"
	"gridpermit/internal/model"

	"gorm.io/gorm"
)

// SubstationRepository 变电站管理仓储。
type SubstationRepository struct {
	db *gorm.DB
}

// NewSubstationRepository 构造变电站管理仓储。
func NewSubstationRepository(db *gorm.DB) *SubstationRepository {
	return &SubstationRepository{db: db}
}

// Create 创建站点。
func (r *SubstationRepository) Create(t *model.Substation) error {
	if err := r.db.Create(t).Error; err != nil {
		return fmt.Errorf("create safety substation: %w", err)
	}
	return nil
}

// FindByID 按 ID 查询站点。
func (r *SubstationRepository) FindByID(id uint64) (*model.Substation, error) {
	var t model.Substation
	if err := r.db.First(&t, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("find safety substation by id: %v", err)
		}
		return nil, fmt.Errorf("find safety substation by id: %w", err)
	}
	return &t, nil
}

// List 分页查询站点。
func (r *SubstationRepository) List(page, pageSize int, operationalState string) ([]model.Substation, int64, error) {
	var list []model.Substation
	var total int64
	q := r.db.Model(&model.Substation{})
	if operationalState != "" {
		q = q.Where("operational_state = ?", operationalState)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count substations: %v", err)
	}
	if err := q.Order("code ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list substations: %v", err)
	}
	return list, total, nil
}

// Update 更新站点。
func (r *SubstationRepository) Update(t *model.Substation) error {
	if err := r.db.Save(t).Error; err != nil {
		return fmt.Errorf("update safety substation: %w", err)
	}
	return nil
}

// CompletedRate returns the percentage of bays currently available.
func (r *SubstationRepository) CompletedRate() (map[string]float64, error) {
	var total, done int64
	if err := r.db.Model(&model.Substation{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count substations: %w", err)
	}
	if err := r.db.Model(&model.Substation{}).Where("operational_state = ?", "available").Count(&done).Error; err != nil {
		return nil, fmt.Errorf("count available substations: %w", err)
	}
	rate := 0.0
	if total > 0 {
		rate = float64(done) / float64(total) * 100
	}
	return map[string]float64{"total": float64(total), "done": float64(done), "rate": rate}, nil
}
