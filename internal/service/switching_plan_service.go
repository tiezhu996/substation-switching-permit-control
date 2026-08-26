package service

import (
	"log/slog"
	"time"

	"gridpermit/internal/constants"
	"gridpermit/internal/model"
	"gridpermit/internal/repository"
	"gridpermit/internal/util"

	"gorm.io/gorm"
)

// SwitchingPlanService owns the safety state machine for switching plans.
type SwitchingPlanService struct {
	db       *gorm.DB
	repo     *repository.SwitchingPlanRepository
	itemRepo *repository.PermitStepRepository
	userRepo *repository.UserRepository
	logger   *slog.Logger
}

func NewSwitchingPlanService(db *gorm.DB, repo *repository.SwitchingPlanRepository,
	itemRepo *repository.PermitStepRepository, userRepo *repository.UserRepository, logger *slog.Logger) *SwitchingPlanService {
	return &SwitchingPlanService{db: db, repo: repo, itemRepo: itemRepo, userRepo: userRepo, logger: logger}
}

// Create persists a draft and an ordered prerequisite chain of permit steps.
func (s *SwitchingPlanService) Create(actorID, substationID uint64, requestID, name, planType, riskLevel, area string,
	planDate time.Time, inspectorID uint64, items []model.PermitStep) (*model.SwitchingPlan, error) {
	if len(items) == 0 {
		return nil, util.NewAppError(constants.CodeValidationFailed, "倒闸计划至少需要一个许可步骤")
	}
	if _, err := s.userRepo.FindByID(actorID); err != nil {
		return nil, util.NewAppError(constants.CodeValidationFailed, "创建人不存在")
	}
	if inspectorID == 0 {
		inspectorID = actorID
	}
	if _, err := s.userRepo.FindByID(inspectorID); err != nil {
		return nil, util.NewAppError(constants.CodeValidationFailed, "操作负责人不存在")
	}
	var substation model.Substation
	if err := s.db.First(&substation, substationID).Error; err != nil {
		return nil, util.NewAppError(constants.CodeValidationFailed, "变电站或间隔不存在")
	}

	plan := &model.SwitchingPlan{}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		*plan = model.SwitchingPlan{
			SubstationID: substationID, Version: 1, RiskLevel: riskLevel, ReviewerIDs: model.JSONList{},
			RequestID: requestID, CreatedBy: actorID, Name: name, PlanType: planType, Area: area,
			PlanDate: planDate, InspectorID: inspectorID, Status: constants.PlanDraft,
		}
		if err := s.repo.CreateTx(tx, plan); err != nil {
			return util.Wrap(err, "SwitchingPlan[name=%s] create failed", name)
		}
		for i := range items {
			items[i].PlanID = plan.ID
			items[i].Sequence = i + 1
			items[i].Status = constants.StepBlocked
			items[i].Passed = false
		}
		if err := s.itemRepo.CreateManyTx(tx, items); err != nil {
			return util.Wrap(err, "SwitchingPlan[id=%d] create items failed", plan.ID)
		}
		for i := range items {
			if i == 0 {
				items[i].Status = constants.StepReady
			} else {
				prior := items[i-1].ID
				items[i].PrerequisiteStep = &prior
			}
			if err := s.itemRepo.UpdateTx(tx, &items[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logger.Info(constants.LogPlanCreateSuccess, "plan_id", plan.ID, "request_id", requestID)
	return plan, nil
}

// SubmitReview moves only the creator's qualified draft into peer review.
func (s *SwitchingPlanService) SubmitReview(id, actorID uint64, requestID string) (*model.SwitchingPlan, error) {
	var result *model.SwitchingPlan
	err := s.db.Transaction(func(tx *gorm.DB) error {
		plan, err := s.repo.FindByIDForUpdate(tx, id)
		if err != nil {
			return util.NewAppError(constants.CodeNotFound, "倒闸计划不存在")
		}
		if !canPlanTransition(plan.Status, constants.PlanReview) {
			return stateConflict(plan.Status, constants.PlanReview)
		}
		if plan.CreatedBy != actorID {
			return util.NewAppError(constants.CodeForbidden, "仅计划创建人可以提交复核")
		}
		if err := ensureQualifiedOperator(tx, plan.InspectorID); err != nil {
			return err
		}
		now := time.Now()
		plan.Status = constants.PlanReview
		plan.SubmittedBy = actorID
		plan.SubmittedAt = &now
		plan.RequestID = requestID
		if err := s.repo.UpdateTx(tx, plan); err != nil {
			return err
		}
		result = plan
		return nil
	})
	return result, err
}

// Review enforces a real two-person boundary. Rejection enters terminal aborted state.
func (s *SwitchingPlanService) Review(id, actorID uint64, decision, comment, requestID string) (*model.SwitchingPlan, error) {
	var result *model.SwitchingPlan
	err := s.db.Transaction(func(tx *gorm.DB) error {
		plan, err := s.repo.FindByIDForUpdate(tx, id)
		if err != nil {
			return util.NewAppError(constants.CodeNotFound, "倒闸计划不存在")
		}
		if !canPlanTransition(plan.Status, decision) {
			return stateConflict(plan.Status, decision)
		}
		if decision != constants.PlanApproved && decision != constants.PlanAborted {
			return util.NewAppError(constants.CodeValidationFailed, "无效的复核决定")
		}
		// 复核必须由与创建人不同的复核人执行，满足双签制。
		if plan.CreatedBy == actorID {
			return util.NewAppError(constants.CodeForbidden, "复核人不能与计划创建人为同一人")
		}
		if plan.SubmittedBy == actorID {
			return util.NewAppError(constants.CodeForbidden, "复核人不能与提交人为同一人")
		}
		// 复核人需具备有效资质。
		if err := ensureQualifiedOperator(tx, actorID); err != nil {
			return err
		}
		now := time.Now()
		plan.Status = decision
		plan.ReviewedBy = actorID
		plan.ReviewerIDs = model.JSONList{u64(actorID)}
		plan.ReviewComment = comment
		plan.RequestID = requestID
		if decision == constants.PlanApproved {
			plan.ApprovedAt = &now
		}
		if err := s.repo.UpdateTx(tx, plan); err != nil {
			return err
		}
		result = plan
		return nil
	})
	return result, err
}

// Start permits execution only after a peer-approved plan and a valid operator credential.
func (s *SwitchingPlanService) Start(id, actorID uint64, requestID string) (*model.SwitchingPlan, error) {
	var result *model.SwitchingPlan
	err := s.db.Transaction(func(tx *gorm.DB) error {
		plan, err := s.repo.FindByIDForUpdate(tx, id)
		if err != nil {
			return util.NewAppError(constants.CodeNotFound, "倒闸计划不存在")
		}
		if !canPlanTransition(plan.Status, constants.PlanExecuting) {
			return stateConflict(plan.Status, constants.PlanExecuting)
		}
		if plan.InspectorID != actorID {
			return util.NewAppError(constants.CodeForbidden, "仅计划指派的操作负责人可以启动执行")
		}
		if err := ensureQualifiedOperator(tx, actorID); err != nil {
			return err
		}
		plan.Status = constants.PlanExecuting
		plan.RequestID = requestID
		if err := s.repo.UpdateTx(tx, plan); err != nil {
			return err
		}
		result = plan
		return nil
	})
	return result, err
}

func ensureQualifiedOperator(tx *gorm.DB, userID uint64) error {
	var count int64
	err := tx.Model(&model.OperatorCertification{}).
		Where("user_id = ? AND status = ? AND (valid_until IS NULL OR valid_until >= ?)", userID, constants.CertApproved, time.Now()).
		Count(&count).Error
	if err != nil {
		return util.Wrap(err, "check operator qualification")
	}
	if count == 0 {
		return util.NewAppError(constants.CodeValidationFailed, "操作员缺少有效的已批准资质")
	}
	return nil
}

func stateConflict(from, to string) error {
	return util.NewAppError(constants.CodeExecutionStatusConflict, "禁止从 "+from+" 迁移到 "+to)
}

func canPlanTransition(from, to string) bool {
	switch from {
	case constants.PlanDraft:
		// 草稿必须先提交复核，禁止直接进入执行。
		return to == constants.PlanReview
	case constants.PlanReview:
		return to == constants.PlanApproved || to == constants.PlanAborted
	case constants.PlanApproved:
		return to == constants.PlanExecuting
	case constants.PlanExecuting:
		return to == constants.PlanCompleted || to == constants.PlanAborted
	default:
		return false
	}
}

// canStepTransition models irreversible, forward-only permit-step progression.
// An acknowledged step never reverts to ready — execution is append-only.
func canStepTransition(from, to string) bool {
	return (from == constants.StepBlocked && to == constants.StepReady) ||
		(from == constants.StepReady && (to == constants.StepAcknowledged || to == constants.StepFailed))
}

func (s *SwitchingPlanService) List(page, pageSize int, status string) ([]model.SwitchingPlan, int64, error) {
	return s.repo.List(page, pageSize, status)
}

func (s *SwitchingPlanService) GetWithItems(id uint64) (*model.SwitchingPlan, []model.PermitStep, error) {
	plan, err := s.repo.FindByID(id)
	if err != nil {
		return nil, nil, util.NewAppError(constants.CodeNotFound, "倒闸计划不存在")
	}
	items, err := s.itemRepo.ListByPlan(id)
	return plan, items, err
}

func (s *SwitchingPlanService) GetTransitions(id uint64) ([]model.StepTransition, error) {
	return s.itemRepo.ListTransitions(id)
}

func (s *SwitchingPlanService) Report(id uint64) (*model.SwitchingPlan, []model.PermitStep, error) {
	return s.GetWithItems(id)
}

func (s *SwitchingPlanService) Stats() (map[string]any, error) {
	total, err := s.repo.Count()
	if err != nil {
		return nil, err
	}
	rate, err := s.repo.CompletedRate()
	if err != nil {
		return nil, err
	}
	return map[string]any{"total": total, "completed_rate": rate["rate"]}, nil
}
