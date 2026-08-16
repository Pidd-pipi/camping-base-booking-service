package service

import (
	"fmt"
	"log/slog"

	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/repository"
	"github.com/ld/campingbase/internal/util"
)

// MaintenanceService 设施维修业务逻辑。
type MaintenanceService interface {
	Create(campsiteID uint, reason, startDate, endDate, remark string) (*model.FacilityMaintenance, error)
	Update(id uint, reason, startDate, endDate, status, remark string) (*model.FacilityMaintenance, error)
	List(page, pageSize int) ([]model.FacilityMaintenance, int64, error)
}

type maintenanceService struct {
	maintenanceRepo repository.MaintenanceRepository
	campsiteRepo    repository.CampsiteRepository
	db              *gorm.DB
	logger          *slog.Logger
}

// NewMaintenanceService 构造设施维修服务。
func NewMaintenanceService(maintenanceRepo repository.MaintenanceRepository, campsiteRepo repository.CampsiteRepository, db *gorm.DB, logger *slog.Logger) MaintenanceService {
	return &maintenanceService{maintenanceRepo: maintenanceRepo, campsiteRepo: campsiteRepo, db: db, logger: logger}
}

func (s *maintenanceService) Create(campsiteID uint, reason, startDate, endDate, remark string) (*model.FacilityMaintenance, error) {
	if reason == "" || campsiteID == 0 {
		return nil, fmt.Errorf("create maintenance: %w", util.ErrValidation)
	}
	if _, err := s.campsiteRepo.FindByID(campsiteID); err != nil {
		return nil, fmt.Errorf("create maintenance campsite[id=%d]: %w", campsiteID, err)
	}
	m := &model.FacilityMaintenance{CampsiteID: campsiteID, Reason: reason, StartDate: startDate, EndDate: endDate, Status: "scheduled", Remark: remark}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if createErr := s.maintenanceRepo.CreateTx(tx, m); createErr != nil {
			return fmt.Errorf("create maintenance: %w", createErr)
		}
		if statusErr := s.campsiteRepo.UpdateStatusTx(tx, campsiteID, constants.CampsiteMaintenance); statusErr != nil {
			return fmt.Errorf("create maintenance update campsite: %w", statusErr)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	s.logger.Info(constants.LogMaintenanceCreated, "maintenance_id", m.ID, "campsite", campsiteID)
	return m, nil
}

func (s *maintenanceService) Update(id uint, reason, startDate, endDate, status, remark string) (*model.FacilityMaintenance, error) {
	m, err := s.maintenanceRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("update maintenance[id=%d]: %w", id, err)
	}
	if reason != "" {
		m.Reason = reason
	}
	if startDate != "" {
		m.StartDate = startDate
	}
	if endDate != "" {
		m.EndDate = endDate
	}
	if status != "" {
		m.Status = status
	}
	if remark != "" {
		m.Remark = remark
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if updateErr := s.maintenanceRepo.UpdateTx(tx, m); updateErr != nil {
			return fmt.Errorf("update maintenance[id=%d]: %w", id, updateErr)
		}
		if m.Status == "done" {
			if statusErr := s.campsiteRepo.UpdateStatusTx(tx, m.CampsiteID, constants.CampsiteAvailable); statusErr != nil {
				return fmt.Errorf("update maintenance campsite: %w", statusErr)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logger.Info(constants.LogMaintenanceUpdated, "maintenance_id", id, "status", status)
	return m, nil
}

func (s *maintenanceService) List(page, pageSize int) ([]model.FacilityMaintenance, int64, error) {
	list, total, err := s.maintenanceRepo.List(page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list maintenance: %w", err)
	}
	s.logger.Info(constants.LogMaintenanceList, "total", total)
	return list, total, nil
}
