package service

import (
	"fmt"
	"log/slog"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/repository"
	"github.com/ld/campingbase/internal/util"
)

// CampsiteService 营位业务逻辑。
type CampsiteService interface {
	Create(name string, areaType constants.CampsiteType, area string, dailyPrice, extraPersonFee int, facilities, photos, description string, x, y int) (*model.Campsite, error)
	Update(id uint, name string, areaType constants.CampsiteType, area string, dailyPrice, extraPersonFee int, facilities, photos, description string, x, y int) (*model.Campsite, error)
	Delete(id uint) error
	List(areaType constants.CampsiteType, status string) ([]model.Campsite, error)
	ChangeStatus(id uint, status constants.CampsiteStatus) (*model.Campsite, error)
	GetByID(id uint) (*model.Campsite, error)
}

type campsiteService struct {
	campsiteRepo repository.CampsiteRepository
	logger       *slog.Logger
}

// NewCampsiteService 构造营位服务。
func NewCampsiteService(campsiteRepo repository.CampsiteRepository, logger *slog.Logger) CampsiteService {
	return &campsiteService{campsiteRepo: campsiteRepo, logger: logger}
}

func (s *campsiteService) Create(name string, areaType constants.CampsiteType, area string, dailyPrice, extraPersonFee int, facilities, photos, description string, x, y int) (*model.Campsite, error) {
	if name == "" || dailyPrice <= 0 || !areaType.Valid() {
		return nil, fmt.Errorf("create campsite: %w", util.ErrValidation)
	}
	campsite := &model.Campsite{Name: name, AreaType: areaType, Area: area, DailyPrice: dailyPrice, ExtraPersonFee: extraPersonFee, Facilities: facilities, Photos: photos, Description: description, X: x, Y: y, Status: constants.CampsiteAvailable}
	if err := s.campsiteRepo.Create(campsite); err != nil {
		return nil, fmt.Errorf("create campsite: %w", err)
	}
	s.logger.Info(constants.LogCampsiteCreated, "campsite_id", campsite.ID, "name", name)
	return campsite, nil
}

func (s *campsiteService) Update(id uint, name string, areaType constants.CampsiteType, area string, dailyPrice, extraPersonFee int, facilities, photos, description string, x, y int) (*model.Campsite, error) {
	campsite, err := s.campsiteRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("update campsite[id=%d]: %w", id, err)
	}
	if name != "" {
		campsite.Name = name
	}
	if areaType.Valid() {
		campsite.AreaType = areaType
	}
	if area != "" {
		campsite.Area = area
	}
	if dailyPrice > 0 {
		campsite.DailyPrice = dailyPrice
	}
	if extraPersonFee >= 0 {
		campsite.ExtraPersonFee = extraPersonFee
	}
	if facilities != "" {
		campsite.Facilities = facilities
	}
	if photos != "" {
		campsite.Photos = photos
	}
	if description != "" {
		campsite.Description = description
	}
	campsite.X = x
	campsite.Y = y
	if err := s.campsiteRepo.Update(campsite); err != nil {
		return nil, fmt.Errorf("update campsite[id=%d]: %w", id, err)
	}
	s.logger.Info(constants.LogCampsiteUpdated, "campsite_id", id)
	return campsite, nil
}

func (s *campsiteService) Delete(id uint) error {
	if err := s.campsiteRepo.Delete(id); err != nil {
		return fmt.Errorf("delete campsite[id=%d]: %w", id, err)
	}
	s.logger.Info(constants.LogCampsiteDeleted, "campsite_id", id)
	return nil
}

func (s *campsiteService) List(areaType constants.CampsiteType, status string) ([]model.Campsite, error) {
	list, err := s.campsiteRepo.List(areaType, status)
	if err != nil {
		return nil, fmt.Errorf("list campsites: %w", err)
	}
	s.logger.Info(constants.LogCampsiteListQueried, "count", len(list))
	return list, nil
}

func (s *campsiteService) ChangeStatus(id uint, status constants.CampsiteStatus) (*model.Campsite, error) {
	campsite, err := s.campsiteRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("change campsite status[id=%d]: %w", id, err)
	}
	if err := s.campsiteRepo.UpdateStatus(id, status); err != nil {
		return nil, fmt.Errorf("change campsite status[id=%d]: %w", id, err)
	}
	campsite.Status = status
	s.logger.Info(constants.LogCampsiteStatusChanged, "campsite_id", id, "status", status)
	return campsite, nil
}

func (s *campsiteService) GetByID(id uint) (*model.Campsite, error) {
	return s.campsiteRepo.FindByID(id)
}
