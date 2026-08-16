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

// EquipmentRentalService 装备租赁业务逻辑。
type EquipmentRentalService interface {
	CreateRental(userID, bookingID, equipmentID uint, quantity int, startDate, endDate string) (*model.EquipmentRental, error)
	Return(rentalID uint, note string) (*model.EquipmentRental, error)
	MarkDamaged(rentalID uint, note string) (*model.EquipmentRental, error)
	List(userID uint, page, pageSize int, status constants.RentalStatus) ([]model.EquipmentRental, int64, error)
}

type equipmentRentalService struct {
	rentalRepo   repository.EquipmentRentalRepository
	equipmentSvc EquipmentService
	db           *gorm.DB
	logger       *slog.Logger
}

// NewEquipmentRentalService 构造装备租赁服务。
func NewEquipmentRentalService(rentalRepo repository.EquipmentRentalRepository, equipmentSvc EquipmentService, db *gorm.DB, logger *slog.Logger) EquipmentRentalService {
	return &equipmentRentalService{rentalRepo: rentalRepo, equipmentSvc: equipmentSvc, db: db, logger: logger}
}

func (s *equipmentRentalService) CreateRental(userID, bookingID, equipmentID uint, quantity int, startDate, endDate string) (*model.EquipmentRental, error) {
	if quantity <= 0 || startDate == "" || endDate == "" {
		return nil, fmt.Errorf("create rental quantity[%d]: %w", quantity, util.ErrValidation)
	}
	rental := &model.EquipmentRental{
		RentalNo: generateRentalNo(), UserID: userID, BookingID: bookingID, EquipmentID: equipmentID,
		Quantity: quantity, StartDate: startDate, EndDate: endDate, Status: constants.RentalRented,
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.equipmentSvc.CheckStockTx(tx, equipmentID, quantity); err != nil {
			return fmt.Errorf("create rental equipment[id=%d]: %w", equipmentID, err)
		}
		if err := s.equipmentSvc.AdjustStockTx(tx, equipmentID, -quantity); err != nil {
			return fmt.Errorf("create rental adjust stock: %w", err)
		}
		if err := s.rentalRepo.CreateTx(tx, rental); err != nil {
			return fmt.Errorf("create rental: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logger.Info(constants.LogRentalCreateSuccess, "rental_id", rental.ID, "equipment", equipmentID, "qty", quantity)
	return rental, nil
}

func (s *equipmentRentalService) Return(rentalID uint, note string) (*model.EquipmentRental, error) {
	rental, err := s.rentalRepo.FindByID(rentalID)
	if err != nil {
		return nil, fmt.Errorf("return rental[id=%d]: %w", rentalID, err)
	}
	if rental.Status != constants.RentalRented {
		return nil, fmt.Errorf("return rental[id=%d] status[%s]: %w", rentalID, rental.Status, util.ErrConflict)
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if transitionErr := s.rentalRepo.TransitionStatusTx(tx, rentalID, rental.Status, constants.RentalReturned); transitionErr != nil {
			return fmt.Errorf("return rental[id=%d] status[%s]: %w", rentalID, rental.Status, transitionErr)
		}
		rental.Status = constants.RentalReturned
		rental.ReturnNote = note
		if updateErr := s.rentalRepo.UpdateTx(tx, rental); updateErr != nil {
			return fmt.Errorf("return rental[id=%d]: %w", rentalID, updateErr)
		}
		if restockErr := s.equipmentSvc.AdjustStockTx(tx, rental.EquipmentID, rental.Quantity); restockErr != nil {
			return fmt.Errorf("return rental[id=%d] restock: %w", rentalID, restockErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logger.Info(constants.LogRentalReturnSuccess, "rental_id", rentalID)
	return rental, nil
}

func (s *equipmentRentalService) MarkDamaged(rentalID uint, note string) (*model.EquipmentRental, error) {
	rental, err := s.rentalRepo.FindByID(rentalID)
	if err != nil {
		return nil, fmt.Errorf("mark damaged rental[id=%d]: %w", rentalID, err)
	}
	if rental.Status != constants.RentalRented {
		return nil, fmt.Errorf("mark damaged rental[id=%d] status[%s]: %w", rentalID, rental.Status, util.ErrConflict)
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if transitionErr := s.rentalRepo.TransitionStatusTx(tx, rentalID, rental.Status, constants.RentalDamaged); transitionErr != nil {
			return fmt.Errorf("mark damaged rental[id=%d] status[%s]: %w", rentalID, rental.Status, transitionErr)
		}
		rental.Status = constants.RentalDamaged
		rental.ReturnNote = note
		if updateErr := s.rentalRepo.UpdateTx(tx, rental); updateErr != nil {
			return fmt.Errorf("mark damaged rental[id=%d]: %w", rentalID, updateErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logger.Warn(constants.LogRentalDamageSuccess, "rental_id", rentalID, "note", note)
	return rental, nil
}

func (s *equipmentRentalService) List(userID uint, page, pageSize int, status constants.RentalStatus) ([]model.EquipmentRental, int64, error) {
	list, total, err := s.rentalRepo.List(userID, page, pageSize, status)
	if err != nil {
		return nil, 0, fmt.Errorf("list rentals: %w", err)
	}
	s.logger.Info(constants.LogRentalListQueried, "user", userID, "total", total)
	return list, total, nil
}

func generateRentalNo() string {
	return fmt.Sprintf("RN%s%04d", time.Now().Format("20060102150405"), time.Now().Nanosecond()%10000)
}
