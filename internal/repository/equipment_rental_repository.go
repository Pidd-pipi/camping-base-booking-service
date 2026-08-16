package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/util"
)

// EquipmentRentalRepository 装备租赁单仓储。
type EquipmentRentalRepository interface {
	Create(rental *model.EquipmentRental) error
	CreateTx(tx *gorm.DB, rental *model.EquipmentRental) error
	FindByID(id uint) (*model.EquipmentRental, error)
	List(userID uint, page, pageSize int, status constants.RentalStatus) ([]model.EquipmentRental, int64, error)
	Update(rental *model.EquipmentRental) error
	UpdateTx(tx *gorm.DB, rental *model.EquipmentRental) error
	TransitionStatusTx(tx *gorm.DB, id uint, from, to constants.RentalStatus) error
}

type equipmentRentalRepository struct {
	db *gorm.DB
}

// NewEquipmentRentalRepository 构造装备租赁单仓储。
func NewEquipmentRentalRepository(db *gorm.DB) EquipmentRentalRepository {
	return &equipmentRentalRepository{db: db}
}

func (r *equipmentRentalRepository) Create(rental *model.EquipmentRental) error {
	return r.CreateTx(nil, rental)
}

func (r *equipmentRentalRepository) CreateTx(tx *gorm.DB, rental *model.EquipmentRental) error {
	if err := dbOrTx(r.db, tx).Create(rental).Error; err != nil {
		return fmt.Errorf("create equipment rental: %w", err)
	}
	return nil
}

func (r *equipmentRentalRepository) FindByID(id uint) (*model.EquipmentRental, error) {
	var rental model.EquipmentRental
	err := r.db.Preload("User").Preload("Booking").Preload("Equipment").First(&rental, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find equipment rental by id: %w", util.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("find equipment rental by id: %w", err)
	}
	return &rental, nil
}

func (r *equipmentRentalRepository) List(userID uint, page, pageSize int, status constants.RentalStatus) ([]model.EquipmentRental, int64, error) {
	var list []model.EquipmentRental
	var total int64
	q := r.db.Model(&model.EquipmentRental{})
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count equipment rentals: %w", err)
	}
	if err := q.Preload("User").Preload("Booking").Preload("Equipment").Offset((page - 1) * pageSize).Limit(pageSize).Order("id desc").Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list equipment rentals: %w", err)
	}
	return list, total, nil
}

func (r *equipmentRentalRepository) Update(rental *model.EquipmentRental) error {
	return r.UpdateTx(nil, rental)
}

func (r *equipmentRentalRepository) UpdateTx(tx *gorm.DB, rental *model.EquipmentRental) error {
	if err := dbOrTx(r.db, tx).Save(rental).Error; err != nil {
		return fmt.Errorf("update equipment rental: %w", err)
	}
	return nil
}

func (r *equipmentRentalRepository) TransitionStatusTx(tx *gorm.DB, id uint, from, to constants.RentalStatus) error {
	res := dbOrTx(r.db, tx).Model(&model.EquipmentRental{}).
		Where("id = ? AND status = ?", id, from).
		Update("status", to)
	if res.Error != nil {
		return fmt.Errorf("transition rental status: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("transition rental status: %w", util.ErrConflict)
	}
	return nil
}
