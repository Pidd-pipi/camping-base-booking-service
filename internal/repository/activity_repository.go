package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/util"
)

// ActivityRepository 活动仓储。
type ActivityRepository interface {
	Create(activity *model.Activity) error
	FindByID(id uint) (*model.Activity, error)
	FindByIDForUpdateTx(tx *gorm.DB, id uint) (*model.Activity, error)
	List(page, pageSize int) ([]model.Activity, int64, error)
	Update(activity *model.Activity) error
	CreateRegistration(reg *model.ActivityRegistration) error
	CreateRegistrationTx(tx *gorm.DB, reg *model.ActivityRegistration) error
	CountRegistration(activityID uint) (int64, error)
	CountRegistrationTx(tx *gorm.DB, activityID uint) (int64, error)
	CountByUserAndActivity(userID, activityID uint) (int64, error)
	CountByUserAndActivityTx(tx *gorm.DB, userID, activityID uint) (int64, error)
	UpdateRegistration(reg *model.ActivityRegistration) error
	UpdateRegistrationTx(tx *gorm.DB, reg *model.ActivityRegistration) error
	ListRegistrations(activityID uint, page, pageSize int) ([]model.ActivityRegistration, int64, error)
}

type activityRepository struct {
	db *gorm.DB
}

// NewActivityRepository 构造活动仓储。
func NewActivityRepository(db *gorm.DB) ActivityRepository {
	return &activityRepository{db: db}
}

func (r *activityRepository) Create(activity *model.Activity) error {
	if err := r.db.Create(activity).Error; err != nil {
		return fmt.Errorf("create activity: %w", err)
	}
	return nil
}

func (r *activityRepository) FindByID(id uint) (*model.Activity, error) {
	return r.FindByIDForUpdateTx(nil, id)
}

func (r *activityRepository) FindByIDForUpdateTx(tx *gorm.DB, id uint) (*model.Activity, error) {
	var a model.Activity
	q := dbOrTx(r.db, tx).Clauses(clause.Locking{Strength: "UPDATE"})
	err := q.First(&a, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find activity by id: %w", util.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("find activity by id: %w", err)
	}
	return &a, nil
}

func (r *activityRepository) List(page, pageSize int) ([]model.Activity, int64, error) {
	var list []model.Activity
	var total int64
	q := r.db.Model(&model.Activity{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count activities: %w", err)
	}
	if err := q.Offset((page - 1) * pageSize).Limit(pageSize).Order("id desc").Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list activities: %w", err)
	}
	return list, total, nil
}

func (r *activityRepository) Update(activity *model.Activity) error {
	if err := r.db.Save(activity).Error; err != nil {
		return fmt.Errorf("update activity: %w", err)
	}
	return nil
}

func (r *activityRepository) CreateRegistration(reg *model.ActivityRegistration) error {
	return r.CreateRegistrationTx(nil, reg)
}

func (r *activityRepository) CreateRegistrationTx(tx *gorm.DB, reg *model.ActivityRegistration) error {
	if err := dbOrTx(r.db, tx).Create(reg).Error; err != nil {
		return fmt.Errorf("create activity registration: %w", err)
	}
	return nil
}

func (r *activityRepository) CountRegistration(activityID uint) (int64, error) {
	return r.CountRegistrationTx(nil, activityID)
}

func (r *activityRepository) CountRegistrationTx(tx *gorm.DB, activityID uint) (int64, error) {
	var count int64
	if err := dbOrTx(r.db, tx).Model(&model.ActivityRegistration{}).Where("activity_id = ? AND status = ?", activityID, "registered").Count(&count).Error; err != nil {
		return 0, fmt.Errorf("count activity registration: %w", err)
	}
	return count, nil
}

func (r *activityRepository) CountByUserAndActivity(userID, activityID uint) (int64, error) {
	return r.CountByUserAndActivityTx(nil, userID, activityID)
}

func (r *activityRepository) CountByUserAndActivityTx(tx *gorm.DB, userID, activityID uint) (int64, error) {
	var count int64
	if err := dbOrTx(r.db, tx).Model(&model.ActivityRegistration{}).Where("user_id = ? AND activity_id = ? AND status = ?", userID, activityID, "registered").Count(&count).Error; err != nil {
		return 0, fmt.Errorf("count user activity registration: %w", err)
	}
	return count, nil
}

func (r *activityRepository) UpdateRegistration(reg *model.ActivityRegistration) error {
	return r.UpdateRegistrationTx(nil, reg)
}

func (r *activityRepository) UpdateRegistrationTx(tx *gorm.DB, reg *model.ActivityRegistration) error {
	if err := dbOrTx(r.db, tx).Save(reg).Error; err != nil {
		return fmt.Errorf("update activity registration: %w", err)
	}
	return nil
}

func (r *activityRepository) ListRegistrations(activityID uint, page, pageSize int) ([]model.ActivityRegistration, int64, error) {
	var list []model.ActivityRegistration
	var total int64
	q := r.db.Model(&model.ActivityRegistration{}).Where("activity_id = ?", activityID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count registrations: %w", err)
	}
	if err := q.Preload("User").Preload("Activity").Offset((page - 1) * pageSize).Limit(pageSize).Order("id desc").Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list registrations: %w", err)
	}
	return list, total, nil
}
