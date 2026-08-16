package service

import (
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/repository"
	"github.com/ld/campingbase/internal/util"
)

// ActivityService 活动业务逻辑。
type ActivityService interface {
	Create(name, activityType, location string, capacity, fee int, startTime, endTime time.Time, description string) (*model.Activity, error)
	Update(id uint, name, activityType, location string, capacity, fee int, startTime, endTime time.Time, status, description string) (*model.Activity, error)
	List(page, pageSize int) ([]model.Activity, int64, error)
	Register(userID, activityID uint) (*model.ActivityRegistration, error)
	CancelRegistration(userID, activityID uint) (*model.ActivityRegistration, error)
	ListRegistrations(activityID uint, page, pageSize int) ([]model.ActivityRegistration, int64, error)
}

type activityService struct {
	activityRepo repository.ActivityRepository
	db           *gorm.DB
	logger       *slog.Logger
}

// NewActivityService 构造活动服务。
func NewActivityService(activityRepo repository.ActivityRepository, db *gorm.DB, logger *slog.Logger) ActivityService {
	return &activityService{activityRepo: activityRepo, db: db, logger: logger}
}

func (s *activityService) Create(name, activityType, location string, capacity, fee int, startTime, endTime time.Time, description string) (*model.Activity, error) {
	if name == "" || capacity <= 0 || startTime.IsZero() || endTime.IsZero() || !endTime.After(startTime) {
		return nil, fmt.Errorf("create activity: %w", util.ErrValidation)
	}
	activity := &model.Activity{Name: name, ActivityType: activityType, Location: location, Capacity: capacity, Fee: fee, StartTime: startTime, EndTime: endTime, Status: "draft", Description: description}
	if err := s.activityRepo.Create(activity); err != nil {
		return nil, fmt.Errorf("create activity: %w", err)
	}
	s.logger.Info(constants.LogActivityCreated, "activity_id", activity.ID, "name", name)
	return activity, nil
}

func (s *activityService) Update(id uint, name, activityType, location string, capacity, fee int, startTime, endTime time.Time, status, description string) (*model.Activity, error) {
	activity, err := s.activityRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("update activity[id=%d]: %w", id, err)
	}
	if name != "" {
		activity.Name = name
	}
	if activityType != "" {
		activity.ActivityType = activityType
	}
	if location != "" {
		activity.Location = location
	}
	if capacity > 0 {
		activity.Capacity = capacity
	}
	if fee >= 0 {
		activity.Fee = fee
	}
	if !startTime.IsZero() {
		activity.StartTime = startTime
	}
	if !endTime.IsZero() {
		activity.EndTime = endTime
	}
	if status != "" {
		activity.Status = status
	}
	if description != "" {
		activity.Description = description
	}
	if err := s.activityRepo.Update(activity); err != nil {
		return nil, fmt.Errorf("update activity[id=%d]: %w", id, err)
	}
	s.logger.Info(constants.LogActivityUpdated, "activity_id", id)
	return activity, nil
}

func (s *activityService) List(page, pageSize int) ([]model.Activity, int64, error) {
	list, total, err := s.activityRepo.List(page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list activities: %w", err)
	}
	for i := range list {
		list[i].Status = resolveActivityStatus(&list[i])
	}
	s.logger.Info(constants.LogActivityListQueried, "total", total)
	return list, total, nil
}

func resolveActivityStatus(a *model.Activity) string {
	now := time.Now()
	if now.Before(a.StartTime) {
		return "draft"
	}
	if now.After(a.EndTime) {
		return "ended"
	}
	return "active"
}

func (s *activityService) Register(userID, activityID uint) (*model.ActivityRegistration, error) {
	reg := &model.ActivityRegistration{UserID: userID, ActivityID: activityID, RegisterNo: generateRegisterNo(), Status: "registered"}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		activity, findErr := s.activityRepo.FindByIDForUpdateTx(tx, activityID)
		if findErr != nil {
			return fmt.Errorf("register activity[id=%d]: %w", activityID, findErr)
		}
		if resolveActivityStatus(activity) != "active" {
			return fmt.Errorf("register activity[id=%d] not active: %w", activityID, util.ErrConflict)
		}
		registered, countErr := s.activityRepo.CountByUserAndActivityTx(tx, userID, activityID)
		if countErr != nil {
			return fmt.Errorf("register activity count: %w", countErr)
		}
		if registered > 0 {
			return fmt.Errorf("register activity user[%d] already: %w", userID, util.ErrConflict)
		}
		count, countErr := s.activityRepo.CountRegistrationTx(tx, activityID)
		if countErr != nil {
			return fmt.Errorf("register activity count: %w", countErr)
		}
		if count >= int64(activity.Capacity) {
			return fmt.Errorf("register activity[id=%d] full: %w", activityID, util.ErrCapacityFull)
		}
		if createErr := s.activityRepo.CreateRegistrationTx(tx, reg); createErr != nil {
			return fmt.Errorf("register activity: %w", createErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logger.Info(constants.LogRegistrationSuccess, "user_id", userID, "activity_id", activityID)
	return reg, nil
}

func (s *activityService) CancelRegistration(userID, activityID uint) (*model.ActivityRegistration, error) {
	regs, _, err := s.activityRepo.ListRegistrations(activityID, 1, 100)
	if err != nil {
		return nil, fmt.Errorf("cancel registration: %w", err)
	}
	var target *model.ActivityRegistration
	for i := range regs {
		if regs[i].UserID == userID && regs[i].Status == "registered" {
			target = &regs[i]
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("cancel registration user[%d] activity[%d]: %w", userID, activityID, util.ErrNotFound)
	}
	target.Status = "cancelled"
	if err := s.activityRepo.UpdateRegistrationTx(nil, target); err != nil {
		return nil, fmt.Errorf("cancel registration: %w", err)
	}
	s.logger.Info(constants.LogRegistrationCancel, "user_id", userID, "activity_id", activityID)
	return target, nil
}

func (s *activityService) ListRegistrations(activityID uint, page, pageSize int) ([]model.ActivityRegistration, int64, error) {
	list, total, err := s.activityRepo.ListRegistrations(activityID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list registrations: %w", err)
	}
	s.logger.Info(constants.LogRegistrationList, "activity_id", activityID, "total", total)
	return list, total, nil
}

func generateRegisterNo() string {
	return fmt.Sprintf("RG%s%04d", time.Now().Format("20060102150405"), time.Now().Nanosecond()%10000)
}
