package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/util"
)

// MaintenanceRepository 设施维修仓储。
type MaintenanceRepository interface {
	Create(m *model.FacilityMaintenance) error
	CreateTx(tx *gorm.DB, m *model.FacilityMaintenance) error
	FindByID(id uint) (*model.FacilityMaintenance, error)
	List(page, pageSize int) ([]model.FacilityMaintenance, int64, error)
	Update(m *model.FacilityMaintenance) error
	UpdateTx(tx *gorm.DB, m *model.FacilityMaintenance) error
}

type maintenanceRepository struct {
	db *gorm.DB
}

// NewMaintenanceRepository 构造设施维修仓储。
func NewMaintenanceRepository(db *gorm.DB) MaintenanceRepository {
	return &maintenanceRepository{db: db}
}

func (r *maintenanceRepository) Create(m *model.FacilityMaintenance) error {
	return r.CreateTx(nil, m)
}

func (r *maintenanceRepository) CreateTx(tx *gorm.DB, m *model.FacilityMaintenance) error {
	if err := dbOrTx(r.db, tx).Create(m).Error; err != nil {
		return fmt.Errorf("create maintenance: %w", err)
	}
	return nil
}

func (r *maintenanceRepository) FindByID(id uint) (*model.FacilityMaintenance, error) {
	var m model.FacilityMaintenance
	err := r.db.Preload("Campsite").First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find maintenance by id: %w", util.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("find maintenance by id: %w", err)
	}
	return &m, nil
}

func (r *maintenanceRepository) List(page, pageSize int) ([]model.FacilityMaintenance, int64, error) {
	var list []model.FacilityMaintenance
	var total int64
	q := r.db.Model(&model.FacilityMaintenance{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count maintenance: %w", err)
	}
	if err := q.Preload("Campsite").Offset((page - 1) * pageSize).Limit(pageSize).Order("id desc").Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list maintenance: %w", err)
	}
	return list, total, nil
}

func (r *maintenanceRepository) Update(m *model.FacilityMaintenance) error {
	return r.UpdateTx(nil, m)
}

func (r *maintenanceRepository) UpdateTx(tx *gorm.DB, m *model.FacilityMaintenance) error {
	if err := dbOrTx(r.db, tx).Save(m).Error; err != nil {
		return fmt.Errorf("update maintenance: %w", err)
	}
	return nil
}
