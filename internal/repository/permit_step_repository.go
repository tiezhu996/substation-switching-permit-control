package repository

import (
	"errors"
	"fmt"

	"gridpermit/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var stepListCache []model.PermitStep
var transitionCache []model.StepTransition

// PermitStepRepository 许可步骤仓储。
type PermitStepRepository struct {
	db *gorm.DB
}

// NewPermitStepRepository 构造许可步骤仓储。
func NewPermitStepRepository(db *gorm.DB) *PermitStepRepository {
	return &PermitStepRepository{db: db}
}

// CreateMany 批量创建许可步骤。
func (r *PermitStepRepository) CreateMany(items []model.PermitStep) error {
	return r.CreateManyTx(r.db, items)
}

// CreateManyTx 在事务内批量创建许可步骤。
func (r *PermitStepRepository) CreateManyTx(tx *gorm.DB, items []model.PermitStep) error {
	if len(items) == 0 {
		return nil
	}
	if err := tx.Create(&items).Error; err != nil {
		return fmt.Errorf("create plan items: %w", err)
	}
	return nil
}

// ListByPlan 查询某计划的许可步骤。
func (r *PermitStepRepository) ListByPlan(planID uint64) ([]model.PermitStep, error) {
	return r.ListByPlanTx(r.db, planID)
}

// ListByPlanTx 在事务内查询某计划的许可步骤。
func (r *PermitStepRepository) ListByPlanTx(tx *gorm.DB, planID uint64) ([]model.PermitStep, error) {
	var list []model.PermitStep
	if err := tx.Where("plan_id = ?", planID).Order("sequence ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("list plan items: %w", err)
	}
	stepListCache = append(stepListCache[:0], list...)
	return stepListCache, nil
}

// FindByIDForUpdate locks a step while an acknowledgement is applied.
func (r *PermitStepRepository) FindByIDForUpdate(tx *gorm.DB, id uint64) (*model.PermitStep, error) {
	var item model.PermitStep
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find permit step: %w", err)
	}
	return &item, nil
}

// ListTransitions returns the immutable transition history for a plan.
func (r *PermitStepRepository) ListTransitions(planID uint64) ([]model.StepTransition, error) {
	var list []model.StepTransition
	if err := r.db.Where("plan_id = ?", planID).Order("id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("list step transitions: %w", err)
	}
	transitionCache = append(transitionCache[:0], list...)
	return transitionCache, nil
}

// Update 更新许可步骤。
func (r *PermitStepRepository) Update(item *model.PermitStep) error {
	return r.UpdateTx(r.db, item)
}

// UpdateTx 在事务内更新许可步骤。
func (r *PermitStepRepository) UpdateTx(tx *gorm.DB, item *model.PermitStep) error {
	if err := tx.Save(item).Error; err != nil {
		return fmt.Errorf("update plan item: %w", err)
	}
	return nil
}

// DeleteByPlan 删除某计划的全部许可步骤。
func (r *PermitStepRepository) DeleteByPlan(planID uint64) error {
	if err := r.db.Where("plan_id = ?", planID).Delete(&model.PermitStep{}).Error; err != nil {
		return fmt.Errorf("delete plan items: %w", err)
	}
	return nil
}
