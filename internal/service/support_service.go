package service

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gridpermit/internal/constants"
	"gridpermit/internal/model"
	"gridpermit/internal/repository"
	"gridpermit/internal/util"
	"log/slog"
	"strings"
	"time"
)

// DashboardService 仪表盘统计业务逻辑。
type DashboardService struct {
	executionSvc  *ExecutionAckService
	planSvc       *SwitchingPlanService
	substationSvc *SubstationService
	certSvc       *OperatorCertificationService
	logger        *slog.Logger
}

// NewDashboardService 构造仪表盘服务。
func NewDashboardService(executionSvc *ExecutionAckService, planSvc *SwitchingPlanService,
	substationSvc *SubstationService, certSvc *OperatorCertificationService, logger *slog.Logger) *DashboardService {
	return &DashboardService{executionSvc: executionSvc, planSvc: planSvc, substationSvc: substationSvc, certSvc: certSvc, logger: logger}
}

// Stats 汇总仪表盘数据。
func (s *DashboardService) Stats() (map[string]any, error) {
	trend, err := s.executionSvc.Trend30()
	if err != nil {
		return nil, err
	}
	distribution, err := s.executionSvc.SeverityDistribution()
	if err != nil {
		return nil, err
	}
	pending, err := s.executionSvc.PendingRectification()
	if err != nil {
		return nil, err
	}
	planStats, err := s.planSvc.Stats()
	if err != nil {
		return nil, err
	}
	substationRate, err := s.substationSvc.CompletedRate()
	if err != nil {
		return nil, err
	}
	expiring, err := s.certSvc.ExpiringSoon()
	if err != nil {
		return nil, err
	}
	result := map[string]any{
		"trend":                     trend,
		"severity_distribution":     distribution,
		"pending_rectification":     pending,
		"plan":                      planStats,
		"substation_completed_rate": substationRate["rate"],
		"expiring_cert_count":       len(expiring),
	}
	s.logger.Info(constants.LogDashboardStats, "data", result)
	return result, nil
}

// OperatorCertificationService 人员资质业务逻辑。
type OperatorCertificationService struct {
	db       *gorm.DB
	repo     *repository.OperatorCertificationRepository
	userRepo *repository.UserRepository
	logger   *slog.Logger
}

// NewOperatorCertificationService 构造人员资质服务。
func NewOperatorCertificationService(db *gorm.DB, repo *repository.OperatorCertificationRepository, userRepo *repository.UserRepository, logger *slog.Logger) *OperatorCertificationService {
	return &OperatorCertificationService{db: db, repo: repo, userRepo: userRepo, logger: logger}
}

// Submit 提交资质。
func (s *OperatorCertificationService) Submit(actorID uint64, actorRole string, userID uint64, certType, certNo, issueOrg string, issueDate, validUntil *time.Time, certPhotoURL string) (*model.OperatorCertification, error) {
	if actorID != userID && actorRole != constants.RoleAdmin {
		return nil, util.NewAppError(constants.CodeForbidden, "只能为本人提交操作资质")
	}
	certType, certNo, issueOrg = strings.TrimSpace(certType), strings.TrimSpace(certNo), strings.TrimSpace(issueOrg)
	if certType == "" || certNo == "" || issueOrg == "" || issueDate == nil || validUntil == nil {
		return nil, util.NewAppError(constants.CodeValidationFailed, "资质类型、证书编号、签发机构和有效期均为必填项")
	}
	if validUntil.Before(*issueDate) || validUntil.Equal(*issueDate) || !validUntil.After(time.Now()) {
		return nil, util.NewAppError(constants.CodeValidationFailed, "资质有效期必须晚于签发日期且尚未过期")
	}
	if _, err := s.userRepo.FindByID(userID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, util.NewAppError(constants.CodeNotFound, "资质所属用户不存在")
		}
		return nil, util.Wrap(err, "OperatorCertification[user_id=%d] submit: user not found", userID)
	}
	c := &model.OperatorCertification{
		UserID: userID, CertType: certType, CertNo: certNo, IssueOrg: issueOrg,
		IssueDate: issueDate, ValidUntil: validUntil, CertPhotoURL: certPhotoURL,
		Status: constants.CertPending,
	}
	if err := s.repo.Create(c); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, util.NewAppError(constants.CodeConflict, "证书编号已存在")
		}
		return nil, util.Wrap(err, "OperatorCertification[user_id=%d] submit create failed", userID)
	}
	s.logger.Info(constants.LogCertSubmitSuccess, "cert_id", c.ID)
	return c, nil
}

// Review 审核资质。
func (s *OperatorCertificationService) Review(id, actorID uint64, status string) (*model.OperatorCertification, error) {
	if status != constants.CertApproved && status != constants.CertRejected {
		return nil, util.NewAppError(constants.CodeValidationFailed, "OperatorCertification[id="+u64(id)+"] review invalid status="+status)
	}
	var c *model.OperatorCertification
	err := s.db.Transaction(func(tx *gorm.DB) error {
		locked, err := s.repo.FindByIDForUpdate(tx, id)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return util.NewAppError(constants.CodeNotFound, "操作资质不存在")
			}
			return util.Wrap(err, "OperatorCertification[id=%d] review find failed", id)
		}
		if locked.UserID == actorID {
			return util.NewAppError(constants.CodeValidationFailed, "资质提交人与审核人必须为不同人员")
		}
		if locked.Status != constants.CertPending {
			return util.NewAppError(constants.CodeExecutionStatusConflict, "OperatorCertification[id="+u64(id)+"] review conflict: status="+locked.Status)
		}
		now := time.Now()
		locked.Status = status
		locked.ReviewedBy = actorID
		locked.ReviewedAt = &now
		if err := s.repo.UpdateTx(tx, locked); err != nil {
			return util.Wrap(err, "OperatorCertification[id=%d] review save failed", id)
		}
		c = locked
		return nil
	})
	if err != nil {
		s.logger.Error(constants.LogPermitReviewFailed, "error", err.Error())
		return nil, err
	}
	s.logger.Info(constants.LogPermitReviewSuccess, "cert_id", c.ID, "status", status)
	return c, nil
}

// List 分页查询资质。
func (s *OperatorCertificationService) List(page, pageSize int, status string, expiring bool) ([]model.OperatorCertification, int64, error) {
	return s.repo.List(page, pageSize, status, expiring)
}

// ListByUser 查询某用户资质。
func (s *OperatorCertificationService) ListByUser(userID uint64) ([]model.OperatorCertification, error) {
	return s.repo.ListByUser(userID)
}

// ExpiringSoon 即将过期资质。
func (s *OperatorCertificationService) ExpiringSoon() ([]model.OperatorCertification, error) {
	list, err := s.repo.ExpiringSoon()
	if err != nil {
		return nil, err
	}
	s.logger.Info(constants.LogCertExpiryWarning, "count", len(list))
	return list, nil
}

// SeedService 启动时幂等写入预置数据。
type SeedService struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewSeedService 构造种子服务。
func NewSeedService(db *gorm.DB, logger *slog.Logger) *SeedService {
	return &SeedService{db: db, logger: logger}
}

// Seed 当 users 表为空时写入种子数据。
func (s *SeedService) Seed() error {
	var count int64
	if err := s.db.Model(&model.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("Admin@123"), bcrypt.DefaultCost)
	userHash, _ := bcrypt.GenerateFromPassword([]byte("User@123"), bcrypt.DefaultCost)
	users := []model.User{
		{Phone: "13800000001", PasswordHash: string(adminHash), Name: "系统管理员", Role: constants.RoleAdmin, Active: true},
		{Phone: "13800000002", PasswordHash: string(userHash), Name: "王安全", Role: constants.RoleSafetyManager, Active: true},
		{Phone: "13800000003", PasswordHash: string(userHash), Name: "李监理", Role: constants.RoleInspector, Active: true},
		{Phone: "13800000004", PasswordHash: string(userHash), Name: "赵工", Role: constants.RoleWorker, Active: true},
	}
	for i := range users {
		if err := s.db.Create(&users[i]).Error; err != nil {
			return err
		}
	}
	plans := []model.SwitchingPlan{
		{SubstationID: 1, Version: 1, RiskLevel: "high", ReviewerIDs: model.JSONList{"2"}, CreatedBy: 4, SubmittedBy: 4, ReviewedBy: 2, Name: "110kV 母联转检修计划", PlanType: constants.PlanRoutine, Area: "110kV 母联间隔", PlanDate: time.Now().AddDate(0, 0, -1), InspectorID: 4, TotalScore: 100, Status: constants.PlanCompleted, PassedCount: 3},
		{SubstationID: 2, Version: 1, RiskLevel: "critical", ReviewerIDs: model.JSONList{}, CreatedBy: 4, Name: "1号主变转冷备用计划", PlanType: constants.PlanSpecial, Area: "主变间隔", PlanDate: time.Now().AddDate(0, 0, 1), InspectorID: 4, Status: constants.PlanDraft},
	}
	for i := range plans {
		if err := s.db.Create(&plans[i]).Error; err != nil {
			return err
		}
	}
	items := []model.PermitStep{
		{PlanID: 1, Sequence: 1, ItemName: "核对调度令编号", Status: constants.StepAcknowledged, Passed: true, AcknowledgedBy: 4},
		{PlanID: 1, Sequence: 2, ItemName: "确认母联开关分位", Status: constants.StepAcknowledged, Passed: true, AcknowledgedBy: 4},
		{PlanID: 1, Sequence: 3, ItemName: "投入检修接地措施", Status: constants.StepAcknowledged, Passed: true, AcknowledgedBy: 4},
		{PlanID: 2, Sequence: 1, ItemName: "核对主变负荷转移完成", Status: constants.StepReady},
		{PlanID: 2, Sequence: 2, ItemName: "断开主变低压侧开关", Status: constants.StepBlocked},
	}
	for i := range items {
		if err := s.db.Create(&items[i]).Error; err != nil {
			return err
		}
	}
	substations := []model.Substation{
		{Code: "SUB-A-110", Name: "城北变电站", VoltageLevel: "110kV", Bay: "母联间隔", OperationalState: "available", Topic: "城北变电站", SubstationType: constants.SubstationRegular, SubstationDate: time.Now(), DurationHours: 1},
		{Code: "SUB-B-220", Name: "临江变电站", VoltageLevel: "220kV", Bay: "1号主变间隔", OperationalState: "maintenance", Topic: "临江变电站", SubstationType: constants.SubstationRegular, SubstationDate: time.Now(), DurationHours: 1},
	}
	for i := range substations {
		if err := s.db.Create(&substations[i]).Error; err != nil {
			return err
		}
	}
	now := time.Now()
	validUntil := now.AddDate(1, 0, 0)
	certs := []model.OperatorCertification{
		{UserID: 4, CertType: "高压电工作业证", CertNo: "HV20260001", IssueOrg: "电力调度中心", IssueDate: &now, ValidUntil: &validUntil, Status: constants.CertApproved, ReviewedBy: 1, ReviewedAt: &now},
		{UserID: 3, CertType: "倒闸操作证", CertNo: "SW20260002", IssueOrg: "电力调度中心", IssueDate: &now, ValidUntil: &validUntil, Status: constants.CertApproved, ReviewedBy: 1, ReviewedAt: &now},
		{UserID: 2, CertType: "安全复核证", CertNo: "RV20260003", IssueOrg: "电力调度中心", IssueDate: &now, ValidUntil: &validUntil, Status: constants.CertApproved, ReviewedBy: 1, ReviewedAt: &now},
	}
	for i := range certs {
		if err := s.db.Create(&certs[i]).Error; err != nil {
			return err
		}
	}
	s.logger.Info("seed data created")
	return nil
}
