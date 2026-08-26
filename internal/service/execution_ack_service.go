package service

import (
	"fmt"
	"log/slog"
	"time"

	"gridpermit/internal/constants"
	"gridpermit/internal/model"
	"gridpermit/internal/repository"
	"gridpermit/internal/util"

	"gorm.io/gorm"
)

// ExecutionAckService applies ordered, irreversible permit-step acknowledgements.
type ExecutionAckService struct {
	db       *gorm.DB
	repo     *repository.ExecutionAckRepository
	planRepo *repository.SwitchingPlanRepository
	itemRepo *repository.PermitStepRepository
	logger   *slog.Logger
}

func NewExecutionAckService(db *gorm.DB, repo *repository.ExecutionAckRepository,
	planRepo *repository.SwitchingPlanRepository, itemRepo *repository.PermitStepRepository, logger *slog.Logger) *ExecutionAckService {
	return &ExecutionAckService{db: db, repo: repo, planRepo: planRepo, itemRepo: itemRepo, logger: logger}
}

// Acknowledge confirms exactly one ready step and records its immutable audit evidence.
func (s *ExecutionAckService) Acknowledge(actorID, planID, stepID uint64, result, abnormalDetail, requestID string) (*model.ExecutionAck, *model.SwitchingPlan, error) {
	if result == constants.StepFailed && abnormalDetail == "" {
		return nil, nil, util.NewAppError(constants.CodeValidationFailed, "异常回执必须填写异常说明")
	}
	var ack *model.ExecutionAck
	var updatedPlan *model.SwitchingPlan
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := ensureQualifiedOperator(tx, actorID); err != nil {
			return err
		}
		plan, err := s.planRepo.FindByIDForUpdate(tx, planID)
		if err != nil {
			return util.NewAppError(constants.CodeNotFound, "倒闸计划不存在")
		}
		if plan.Status != constants.PlanExecuting {
			return stateConflict(plan.Status, constants.PlanExecuting)
		}
		if plan.InspectorID != actorID {
			return util.NewAppError(constants.CodeForbidden, "仅计划指派的操作负责人可以提交执行回执")
		}
		step, err := s.itemRepo.FindByIDForUpdate(tx, stepID)
		if err != nil || step.PlanID != planID {
			return util.NewAppError(constants.CodeNotFound, "许可步骤不存在")
		}
		if step.Status != constants.StepReady {
			return util.NewAppError(constants.CodeExecutionStatusConflict, "仅可确认当前 ready 步骤")
		}

		now := time.Now()
		toStatus := constants.StepAcknowledged
		passed := true
		severity := constants.SeverityMinor
		if result == constants.StepFailed {
			toStatus = constants.StepFailed
			passed = false
			severity = constants.SeverityMajor
		}
		if !canStepTransition(step.Status, toStatus) {
			return stateConflict(step.Status, toStatus)
		}
		ack = &model.ExecutionAck{
			PlanID: planID, StepID: stepID, OperatorID: actorID, Result: result,
			AbnormalDetail: abnormalDetail, RequestID: requestID,
			Title: fmt.Sprintf("计划 #%d 步骤 #%d 回执", planID, stepID), OccurredAt: now,
			SeverityLevel: severity, Category: "倒闸回执", Status: result, ReporterID: actorID, CreatedAt: now,
		}
		if err := s.repo.CreateTx(tx, ack); err != nil {
			return err
		}
		fromStatus := step.Status
		step.Status = toStatus
		step.Passed = passed
		step.Remark = abnormalDetail
		step.AcknowledgedBy = actorID
		step.AcknowledgedAt = &now
		if err := s.itemRepo.UpdateTx(tx, step); err != nil {
			return err
		}
		if err := tx.Create(&model.StepTransition{
			PlanID: planID, StepID: stepID, FromStatus: fromStatus, ToStatus: toStatus,
			ActorID: actorID, RequestID: requestID, Detail: abnormalDetail, CreatedAt: now,
		}).Error; err != nil {
			return util.Wrap(err, "record permit-step transition")
		}

		steps, err := s.itemRepo.ListByPlanTx(tx, planID)
		if err != nil {
			return err
		}
		acknowledged := 0
		if result == constants.StepFailed {
			plan.Status = constants.PlanAborted
			plan.IssueCount++
		} else {
			var next *model.PermitStep
			for i := range steps {
				if steps[i].Status == constants.StepAcknowledged {
					acknowledged++
					continue
				}
				if steps[i].Status == constants.StepBlocked && next == nil {
					next = &steps[i]
				}
			}
			plan.PassedCount = acknowledged
			if next == nil {
				plan.Status = constants.PlanCompleted
				plan.TotalScore = 100
			} else {
				before := next.Status
				if !canStepTransition(before, constants.StepReady) {
					return stateConflict(before, constants.StepReady)
				}
				next.Status = constants.StepReady
				if err := s.itemRepo.UpdateTx(tx, next); err != nil {
					return err
				}
				if err := tx.Create(&model.StepTransition{
					PlanID: planID, StepID: next.ID, FromStatus: before, ToStatus: constants.StepReady,
					ActorID: actorID, RequestID: requestID, Detail: "前置步骤已确认，自动解锁", CreatedAt: now,
				}).Error; err != nil {
					return util.Wrap(err, "record permit-step unlock")
				}
			}
		}
		plan.RequestID = requestID
		if err := s.planRepo.UpdateTx(tx, plan); err != nil {
			return err
		}
		updatedPlan = plan
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	s.logger.Info(constants.LogExecutionReportSuccess, "ack_id", ack.ID, "plan_id", planID, "step_id", stepID, "request_id", requestID)
	return ack, updatedPlan, nil
}

func (s *ExecutionAckService) List(page, pageSize int, planID uint64, result string) ([]model.ExecutionAck, int64, error) {
	return s.repo.List(page, pageSize, planID, result)
}

func (s *ExecutionAckService) Get(id uint64) (*model.ExecutionAck, error) {
	return s.repo.FindByID(id)
}

func (s *ExecutionAckService) Trend30() ([]map[string]any, error) {
	return s.repo.Trend30()
}

func (s *ExecutionAckService) SeverityDistribution() ([]map[string]any, error) {
	return s.repo.SeverityDistribution()
}

func (s *ExecutionAckService) PendingRectification() ([]model.ExecutionAck, error) {
	return s.repo.PendingRectification()
}

func u64(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
