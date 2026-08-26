package repository

import (
	"errors"
	"fmt"
	"time"

	"gridpermit/internal/constants"
	"gridpermit/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SwitchingPlanRepository 倒闸计划仓储。
type SwitchingPlanRepository struct {
	db *gorm.DB
}

// NewSwitchingPlanRepository 构造倒闸计划仓储。
func NewSwitchingPlanRepository(db *gorm.DB) *SwitchingPlanRepository {
	return &SwitchingPlanRepository{db: db}
}

// Create 创建计划计划。
func (r *SwitchingPlanRepository) Create(i *model.SwitchingPlan) error {
	return r.CreateTx(r.db, i)
}

// CreateTx 在事务内创建计划计划。
func (r *SwitchingPlanRepository) CreateTx(tx *gorm.DB, i *model.SwitchingPlan) error {
	if err := tx.Create(i).Error; err != nil {
		return fmt.Errorf("create safety plan: %w", err)
	}
	return nil
}

// FindByID 按 ID 查询计划。
func (r *SwitchingPlanRepository) FindByID(id uint64) (*model.SwitchingPlan, error) {
	return r.findByID(r.db, id, false)
}

// FindByIDForUpdate 在事务内锁定计划行。
func (r *SwitchingPlanRepository) FindByIDForUpdate(tx *gorm.DB, id uint64) (*model.SwitchingPlan, error) {
	return r.findByID(tx, id, true)
}

func (r *SwitchingPlanRepository) findByID(db *gorm.DB, id uint64, forUpdate bool) (*model.SwitchingPlan, error) {
	var i model.SwitchingPlan
	q := db
	if forUpdate {
		q = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := q.First(&i, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find safety plan by id: %w", err)
	}
	return &i, nil
}

// List 分页查询计划计划。
func (r *SwitchingPlanRepository) List(page, pageSize int, status string) ([]model.SwitchingPlan, int64, error) {
	var list []model.SwitchingPlan
	var total int64
	q := r.db.Model(&model.SwitchingPlan{})
	if status == constants.PlanReview {
		q = q.Where("status IN ?", []string{status, constants.PlanDraft})
	} else if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count plans: %w", err)
	}
	if err := q.Order("plan_date DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list plans: %w", err)
	}
	return list, total, nil
}

// Update 更新计划。
func (r *SwitchingPlanRepository) Update(i *model.SwitchingPlan) error {
	return r.UpdateTx(r.db, i)
}

// UpdateTx 在事务内更新计划。
func (r *SwitchingPlanRepository) UpdateTx(tx *gorm.DB, i *model.SwitchingPlan) error {
	if err := tx.Save(i).Error; err != nil {
		return fmt.Errorf("update safety plan: %w", err)
	}
	return nil
}

// Count 统计计划总数。
func (r *SwitchingPlanRepository) Count() (int64, error) {
	var n int64
	if err := r.db.Model(&model.SwitchingPlan{}).Count(&n).Error; err != nil {
		return 0, fmt.Errorf("count plans: %w", err)
	}
	return n, nil
}

// CompletedRate 本月完成率。
func (r *SwitchingPlanRepository) CompletedRate() (map[string]float64, error) {
	start := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 1, 0)
	var total, completed int64
	if err := r.db.Model(&model.SwitchingPlan{}).Where("created_at >= ? AND created_at < ?", start, end).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count month plans: %w", err)
	}
	if err := r.db.Model(&model.SwitchingPlan{}).
		Where("created_at >= ? AND created_at < ? AND status = ?", start, end, "completed").Count(&completed).Error; err != nil {
		return nil, fmt.Errorf("count completed: %w", err)
	}
	rate := 0.0
	if total > 0 {
		rate = float64(completed) / float64(total) * 100
	}
	return map[string]float64{"total": float64(total), "completed": float64(completed), "rate": rate}, nil
}
