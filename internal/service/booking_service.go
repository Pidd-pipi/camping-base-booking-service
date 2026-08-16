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

// BookingService 预约业务逻辑。
type BookingService interface {
	Create(userID, campsiteID uint, checkIn, checkOut string, persons int) (*model.Booking, error)
	CalculatePrice(campsiteID uint, checkIn, checkOut string, persons int) (int, error)
	List(userID uint, page, pageSize int, status constants.BookingStatus) ([]model.Booking, int64, error)
	Calendar(start, end string) ([]model.Booking, error)
	Confirm(bookingID uint) (*model.Booking, error)
	CheckIn(bookingID uint) (*model.Booking, error)
	CheckOut(bookingID uint) (*model.Booking, error)
	Cancel(userID, bookingID uint) (*model.Booking, error)
}

type bookingService struct {
	bookingRepo  repository.BookingRepository
	campsiteRepo repository.CampsiteRepository
	db           *gorm.DB
	logger       *slog.Logger
}

// NewBookingService 构造预约服务。
func NewBookingService(bookingRepo repository.BookingRepository, campsiteRepo repository.CampsiteRepository, db *gorm.DB, logger *slog.Logger) BookingService {
	return &bookingService{bookingRepo: bookingRepo, campsiteRepo: campsiteRepo, db: db, logger: logger}
}

func (s *bookingService) Create(userID, campsiteID uint, checkIn, checkOut string, persons int) (*model.Booking, error) {
	if checkIn == "" || checkOut == "" || checkOut <= checkIn || persons <= 0 {
		return nil, fmt.Errorf("create booking date[%s~%s] persons[%d]: %w", checkIn, checkOut, persons, util.ErrValidation)
	}
	campsite, err := s.campsiteRepo.FindByID(campsiteID)
	if err != nil {
		return nil, fmt.Errorf("create booking campsite[id=%d]: %w", campsiteID, err)
	}
	if campsite.Status == constants.CampsiteMaintenance {
		return nil, fmt.Errorf("create booking campsite[id=%d] maintenance: %w", campsiteID, util.ErrConflict)
	}
	total, err := s.CalculatePrice(campsiteID, checkIn, checkOut, persons)
	if err != nil {
		return nil, fmt.Errorf("create booking price: %w", err)
	}
	booking := &model.Booking{
		BookingNo: generateBookingNo(), UserID: userID, CampsiteID: campsiteID,
		CheckInDate: checkIn, CheckOutDate: checkOut, Persons: persons, TotalPrice: total,
		Status: constants.BookingPending,
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		conflict, countErr := s.bookingRepo.CountConflictTx(tx, campsiteID, checkIn, checkOut)
		if countErr != nil {
			return fmt.Errorf("create booking conflict: %w", countErr)
		}
		if conflict > 0 {
			s.logger.Warn(constants.LogBookingConflict, "campsite_id", campsiteID, "range", checkIn+"~"+checkOut)
			return fmt.Errorf("create booking campsite[id=%d] %s~%s: %w", campsiteID, checkIn, checkOut, util.ErrCampsiteConflict)
		}
		if createErr := s.bookingRepo.CreateTx(tx, booking); createErr != nil {
			return fmt.Errorf("create booking: %w", createErr)
		}
		if statusErr := s.campsiteRepo.UpdateStatusTx(tx, campsiteID, constants.CampsiteBooked); statusErr != nil {
			return fmt.Errorf("create booking update campsite: %w", statusErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.logger.Info(constants.LogBookingCreateSuccess, "booking_id", booking.ID, "user", userID, "campsite", campsiteID, "price", total)
	return booking, nil
}

// CalculatePrice 计算营位费 + 人数附加费。
func (s *bookingService) CalculatePrice(campsiteID uint, checkIn, checkOut string, persons int) (int, error) {
	campsite, err := s.campsiteRepo.FindByID(campsiteID)
	if err != nil {
		return 0, fmt.Errorf("calculate price campsite[id=%d]: %w", campsiteID, err)
	}
	days := util.CalcDays(checkIn, checkOut)
	basePersons := 3
	total := util.CalcTotalPrice(campsite.DailyPrice, campsite.ExtraPersonFee, persons, basePersons, days)
	s.logger.Info(constants.LogBookingPriceCalculated, "campsite_id", campsiteID, "days", days, "price", total)
	return total, nil
}

func (s *bookingService) List(userID uint, page, pageSize int, status constants.BookingStatus) ([]model.Booking, int64, error) {
	list, total, err := s.bookingRepo.List(userID, page, pageSize, status)
	if err != nil {
		return nil, 0, fmt.Errorf("list bookings: %w", err)
	}
	s.logger.Info(constants.LogBookingListQueried, "user", userID, "total", total)
	return list, total, nil
}

func (s *bookingService) Calendar(start, end string) ([]model.Booking, error) {
	list, err := s.bookingRepo.ListByDateRange(start, end)
	if err != nil {
		return nil, fmt.Errorf("calendar: %w", err)
	}
	return list, nil
}

func (s *bookingService) Confirm(bookingID uint) (*model.Booking, error) {
	booking, err := s.bookingRepo.FindByID(bookingID)
	if err != nil {
		return nil, fmt.Errorf("confirm booking[id=%d]: %w", bookingID, err)
	}
	if !constants.CanBookingTransition(booking.Status, constants.BookingConfirmed) {
		return nil, fmt.Errorf("confirm booking[id=%d] status[%s]: %w", bookingID, booking.Status, util.ErrConflict)
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if transitionErr := s.bookingRepo.TransitionStatusTx(tx, bookingID, booking.Status, constants.BookingConfirmed); transitionErr != nil {
			return fmt.Errorf("confirm booking[id=%d] status[%s]: %w", bookingID, booking.Status, transitionErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	booking.Status = constants.BookingConfirmed
	s.logger.Info(constants.LogBookingConfirmSuccess, "booking_id", bookingID)
	return booking, nil
}

func (s *bookingService) CheckIn(bookingID uint) (*model.Booking, error) {
	booking, err := s.bookingRepo.FindByID(bookingID)
	if err != nil {
		return nil, fmt.Errorf("check in booking[id=%d]: %w", bookingID, err)
	}
	if !constants.CanBookingTransition(booking.Status, constants.BookingCheckedIn) {
		return nil, fmt.Errorf("check in booking[id=%d] status[%s]: %w", bookingID, booking.Status, util.ErrConflict)
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if transitionErr := s.bookingRepo.TransitionStatusTx(tx, bookingID, booking.Status, constants.BookingCheckedIn); transitionErr != nil {
			return fmt.Errorf("check in booking[id=%d] status[%s]: %w", bookingID, booking.Status, transitionErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	booking.Status = constants.BookingCheckedIn
	s.logger.Info(constants.LogBookingCheckInSuccess, "booking_id", bookingID)
	return booking, nil
}

func (s *bookingService) CheckOut(bookingID uint) (*model.Booking, error) {
	booking, err := s.bookingRepo.FindByID(bookingID)
	if err != nil {
		return nil, fmt.Errorf("check out booking[id=%d]: %w", bookingID, err)
	}
	if !constants.CanBookingTransition(booking.Status, constants.BookingCompleted) {
		return nil, fmt.Errorf("check out booking[id=%d] status[%s]: %w", bookingID, booking.Status, util.ErrConflict)
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if transitionErr := s.bookingRepo.TransitionStatusTx(tx, bookingID, booking.Status, constants.BookingCompleted); transitionErr != nil {
			return fmt.Errorf("check out booking[id=%d] status[%s]: %w", bookingID, booking.Status, transitionErr)
		}
		if statusErr := s.campsiteRepo.UpdateStatusTx(tx, booking.CampsiteID, constants.CampsiteAvailable); statusErr != nil {
			return fmt.Errorf("check out update campsite: %w", statusErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	booking.Status = constants.BookingCompleted
	s.logger.Info(constants.LogBookingCheckOutSuccess, "booking_id", bookingID)
	return booking, nil
}

func (s *bookingService) Cancel(userID, bookingID uint) (*model.Booking, error) {
	booking, err := s.bookingRepo.FindByID(bookingID)
	if err != nil {
		return nil, fmt.Errorf("cancel booking[id=%d]: %w", bookingID, err)
	}
	if booking.UserID != userID {
		return nil, fmt.Errorf("cancel booking[id=%d] not owner: %w", bookingID, util.ErrForbidden)
	}
	if !constants.CanBookingTransition(booking.Status, constants.BookingCancelled) {
		return nil, fmt.Errorf("cancel booking[id=%d] status[%s]: %w", bookingID, booking.Status, util.ErrConflict)
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if transitionErr := s.bookingRepo.TransitionStatusTx(tx, bookingID, booking.Status, constants.BookingCancelled); transitionErr != nil {
			return fmt.Errorf("cancel booking[id=%d] status[%s]: %w", bookingID, booking.Status, transitionErr)
		}
		if statusErr := s.campsiteRepo.UpdateStatusTx(tx, booking.CampsiteID, constants.CampsiteAvailable); statusErr != nil {
			return fmt.Errorf("cancel booking update campsite: %w", statusErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	booking.Status = constants.BookingCancelled
	s.logger.Info(constants.LogBookingCancelSuccess, "booking_id", bookingID)
	return booking, nil
}

func generateBookingNo() string {
	return fmt.Sprintf("CB%s%04d", time.Now().Format("20060102150405"), time.Now().Nanosecond()%10000)
}
