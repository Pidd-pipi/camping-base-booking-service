package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/util"
)

// CampsiteRepository 营位仓储。
type CampsiteRepository interface {
	Create(campsite *model.Campsite) error
	FindByID(id uint) (*model.Campsite, error)
	List(areaType constants.CampsiteType, status string) ([]model.Campsite, error)
	Update(campsite *model.Campsite) error
	Delete(id uint) error
	UpdateStatus(id uint, status constants.CampsiteStatus) error
	UpdateStatusTx(tx *gorm.DB, id uint, status constants.CampsiteStatus) error
}

type campsiteRepository struct {
	db *gorm.DB
}

// NewCampsiteRepository 构造营位仓储。
func NewCampsiteRepository(db *gorm.DB) CampsiteRepository {
	return &campsiteRepository{db: db}
}

func (r *campsiteRepository) Create(campsite *model.Campsite) error {
	if err := r.db.Create(campsite).Error; err != nil {
		return fmt.Errorf("create campsite: %w", err)
	}
	return nil
}

func (r *campsiteRepository) FindByID(id uint) (*model.Campsite, error) {
	var c model.Campsite
	err := r.db.First(&c, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find campsite by id: %w", util.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("find campsite by id: %w", err)
	}
	return &c, nil
}

func (r *campsiteRepository) List(areaType constants.CampsiteType, status string) ([]model.Campsite, error) {
	var list []model.Campsite
	q := r.db.Order("id asc")
	if areaType != "" {
		q = q.Where("area_type = ?", areaType)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, fmt.Errorf("list campsites: %w", err)
	}
	return list, nil
}

func (r *campsiteRepository) Update(campsite *model.Campsite) error {
	if err := r.db.Save(campsite).Error; err != nil {
		return fmt.Errorf("update campsite: %w", err)
	}
	return nil
}

func (r *campsiteRepository) Delete(id uint) error {
	res := r.db.Delete(&model.Campsite{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete campsite: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("delete campsite: %w", util.ErrNotFound)
	}
	return nil
}

func (r *campsiteRepository) UpdateStatus(id uint, status constants.CampsiteStatus) error {
	return r.UpdateStatusTx(nil, id, status)
}

func (r *campsiteRepository) UpdateStatusTx(tx *gorm.DB, id uint, status constants.CampsiteStatus) error {
	res := dbOrTx(r.db, tx).Model(&model.Campsite{}).Where("id = ?", id).Update("status", status)
	if res.Error != nil {
		return fmt.Errorf("update campsite status: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("update campsite status: %w", util.ErrNotFound)
	}
	return nil
}
