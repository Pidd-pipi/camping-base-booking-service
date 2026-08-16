package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/util"
)

// EquipmentRepository 装备仓储。
type EquipmentRepository interface {
	Create(equipment *model.Equipment) error
	FindByID(id uint) (*model.Equipment, error)
	List(category constants.EquipmentCategory) ([]model.Equipment, error)
	Update(equipment *model.Equipment) error
	Delete(id uint) error
	AdjustStock(id uint, delta int) error
	AdjustStockTx(tx *gorm.DB, id uint, delta int) error
}

type equipmentRepository struct {
	db *gorm.DB
}

// NewEquipmentRepository 构造装备仓储。
func NewEquipmentRepository(db *gorm.DB) EquipmentRepository {
	return &equipmentRepository{db: db}
}

func (r *equipmentRepository) Create(equipment *model.Equipment) error {
	if err := r.db.Create(equipment).Error; err != nil {
		return fmt.Errorf("create equipment: %w", err)
	}
	return nil
}

func (r *equipmentRepository) FindByID(id uint) (*model.Equipment, error) {
	var e model.Equipment
	err := r.db.First(&e, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find equipment by id: %w", util.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("find equipment by id: %w", err)
	}
	return &e, nil
}

func (r *equipmentRepository) List(category constants.EquipmentCategory) ([]model.Equipment, error) {
	var list []model.Equipment
	q := r.db.Order("id asc")
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, fmt.Errorf("list equipment: %w", err)
	}
	return list, nil
}

func (r *equipmentRepository) Update(equipment *model.Equipment) error {
	if err := r.db.Save(equipment).Error; err != nil {
		return fmt.Errorf("update equipment: %w", err)
	}
	return nil
}

func (r *equipmentRepository) Delete(id uint) error {
	res := r.db.Delete(&model.Equipment{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete equipment: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("delete equipment: %w", util.ErrNotFound)
	}
	return nil
}

func (r *equipmentRepository) AdjustStock(id uint, delta int) error {
	return r.AdjustStockTx(nil, id, delta)
}

func (r *equipmentRepository) AdjustStockTx(tx *gorm.DB, id uint, delta int) error {
	res := dbOrTx(r.db, tx).Model(&model.Equipment{}).Where("id = ? AND stock + ? >= 0", id, delta).UpdateColumn("stock", gorm.Expr("stock + ?", delta))
	if res.Error != nil {
		return fmt.Errorf("adjust equipment stock: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("adjust equipment stock: %w", util.ErrConflict)
	}
	return nil
}
