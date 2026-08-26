package service

import (
	"log/slog"
	"time"

	"gridpermit/internal/constants"
	"gridpermit/internal/model"
	"gridpermit/internal/repository"
	"gridpermit/internal/util"
)

// SubstationService 变电站管理业务逻辑。
type SubstationService struct {
	repo     *repository.SubstationRepository
	userRepo *repository.UserRepository
	logger   *slog.Logger
}

// NewSubstationService 构造变电站管理服务。
func NewSubstationService(repo *repository.SubstationRepository, userRepo *repository.UserRepository, logger *slog.Logger) *SubstationService {
	return &SubstationService{repo: repo, userRepo: userRepo, logger: logger}
}

// Create creates one substation/bay topology record.
func (s *SubstationService) Create(code, name, voltageLevel, bay, operationalState string) (*model.Substation, error) {
	t := &model.Substation{
		Code: code, Name: name, VoltageLevel: voltageLevel, Bay: bay, OperationalState: operationalState,
		// Keep legacy non-null columns populated for installations upgraded from the original schema.
		Topic: name, SubstationType: constants.SubstationRegular, SubstationDate: time.Now(), DurationHours: 1,
	}
	if err := s.repo.Create(t); err != nil {
		return nil, util.Wrap(err, "Substation[code=%s] create failed", code)
	}
	s.logger.Info(constants.LogSubstationCreateSuccess, "substation_id", t.ID)
	return t, nil
}

// Record 记录站点成绩（签到 + 通过率）。
func (s *SubstationService) Record(id uint64, participantIDs []string, passRate float64) (*model.Substation, error) {
	t, err := s.repo.FindByID(id)
	if err != nil {
		return nil, util.Wrap(err, "Substation[id=%d] record find failed", id)
	}
	if participantIDs != nil {
		t.ParticipantIDs = model.JSONList(participantIDs)
	}
	if passRate >= 0 {
		t.PassRate = passRate
	}
	if err := s.repo.Update(t); err != nil {
		return nil, util.Wrap(err, "Substation[id=%d] record save failed", id)
	}
	s.logger.Info(constants.LogSubstationRecordSuccess, "substation_id", t.ID, "pass_rate", passRate)
	return t, nil
}

// List 分页查询站点。
func (s *SubstationService) List(page, pageSize int, operationalState string) ([]model.Substation, int64, error) {
	return s.repo.List(page, pageSize, operationalState)
}

// Get 站点详情。
func (s *SubstationService) Get(id uint64) (*model.Substation, error) {
	return s.repo.FindByID(id)
}

// CompletedRate 本月站点完成率。
func (s *SubstationService) CompletedRate() (map[string]float64, error) {
	return s.repo.CompletedRate()
}
