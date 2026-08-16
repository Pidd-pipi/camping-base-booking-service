package service

import (
	"errors"
	"fmt"
	"log/slog"

	"gorm.io/gorm"

	"github.com/ld/campingbase/internal/constants"
	"github.com/ld/campingbase/internal/model"
	"github.com/ld/campingbase/internal/repository"
	"github.com/ld/campingbase/internal/util"
)

// EquipmentService 装备业务逻辑。
type EquipmentService interface {
	Create(name string, category constants.EquipmentCategory, stock, rentalFee int, description string) (*model.Equipment, error)
	Update(id uint, name string, category constants.EquipmentCategory, stock, rentalFee int, status, description string) (*model.Equipment, error)
	Delete(id uint) error
	List(category constants.EquipmentCategory) ([]model.Equipment, error)
	AdjustStock(id uint, delta int) error
	AdjustStockTx(tx *gorm.DB, id uint, delta int) error
	CheckStock(id uint, qty int) error
	CheckStockTx(tx *gorm.DB, id uint, qty int) error
}

type equipmentService struct {
	equipmentRepo repository.EquipmentRepository
	db            *gorm.DB
	logger        *slog.Logger
}

// NewEquipmentService 构造装备服务。
func NewEquipmentService(equipmentRepo repository.EquipmentRepository, db *gorm.DB, logger *slog.Logger) EquipmentService {
	return &equipmentService{equipmentRepo: equipmentRepo, db: db, logger: logger}
}

func (s *equipmentService) Create(name string, category constants.EquipmentCategory, stock, rentalFee int, description string) (*model.Equipment, error) {
	if name == "" || rentalFee <= 0 || stock < 0 {
		return nil, fmt.Errorf("create equipment: %w", util.ErrValidation)
	}
	equipment := &model.Equipment{Name: name, Category: category, Stock: stock, RentalFee: rentalFee, Status: "available", Description: description}
	if err := s.equipmentRepo.Create(equipment); err != nil {
		return nil, fmt.Errorf("create equipment: %w", err)
	}
	s.logger.Info(constants.LogEquipmentCreated, "equipment_id", equipment.ID, "name", name)
	return equipment, nil
}

func (s *equipmentService) Update(id uint, name string, category constants.EquipmentCategory, stock, rentalFee int, status, description string) (*model.Equipment, error) {
	equipment, err := s.equipmentRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("update equipment[id=%d]: %w", id, err)
	}
	if name != "" {
		equipment.Name = name
	}
	if category != "" {
		equipment.Category = category
	}
	if stock >= 0 {
		equipment.Stock = stock
	}
	if rentalFee > 0 {
		equipment.RentalFee = rentalFee
	}
	if status != "" {
		equipment.Status = status
	}
	if description != "" {
		equipment.Description = description
	}
	if err := s.equipmentRepo.Update(equipment); err != nil {
		return nil, fmt.Errorf("update equipment[id=%d]: %w", id, err)
	}
	s.logger.Info(constants.LogEquipmentUpdated, "equipment_id", id)
	return equipment, nil
}

func (s *equipmentService) Delete(id uint) error {
	if err := s.equipmentRepo.Delete(id); err != nil {
		return fmt.Errorf("delete equipment[id=%d]: %w", id, err)
	}
	s.logger.Info(constants.LogEquipmentDeleted, "equipment_id", id)
	return nil
}

func (s *equipmentService) List(category constants.EquipmentCategory) ([]model.Equipment, error) {
	list, err := s.equipmentRepo.List(category)
	if err != nil {
		return nil, fmt.Errorf("list equipment: %w", err)
	}
	s.logger.Info(constants.LogEquipmentListQueried, "count", len(list))
	return list, nil
}

func (s *equipmentService) AdjustStock(id uint, delta int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		return s.AdjustStockTx(tx, id, delta)
	})
}

func (s *equipmentService) AdjustStockTx(tx *gorm.DB, id uint, delta int) error {
	if err := s.equipmentRepo.AdjustStockTx(tx, id, delta); err != nil {
		if errors.Is(err, util.ErrConflict) {
			return fmt.Errorf("adjust stock equipment[id=%d]: %w", id, util.ErrSoldOut)
		}
		return fmt.Errorf("adjust stock equipment[id=%d]: %w", id, err)
	}
	s.logger.Info(constants.LogEquipmentStockAdjusted, "equipment_id", id, "delta", delta)
	return nil
}

func (s *equipmentService) CheckStock(id uint, qty int) error {
	return s.CheckStockTx(nil, id, qty)
}

func (s *equipmentService) CheckStockTx(tx *gorm.DB, id uint, qty int) error {
	equipment, err := s.equipmentRepo.FindByID(id)
	if err != nil {
		return fmt.Errorf("check stock equipment[id=%d]: %w", id, err)
	}
	if equipment.Stock < qty {
		return fmt.Errorf("check stock equipment[id=%d] have[%d] need[%d]: %w", id, equipment.Stock, qty, util.ErrSoldOut)
	}
	return nil
}
