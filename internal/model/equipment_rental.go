package model

import (
	"time"

	"github.com/ld/campingbase/internal/constants"
)

// EquipmentRental 装备租赁单。
type EquipmentRental struct {
	ID           uint                    `gorm:"primaryKey" json:"id"`
	RentalNo     string                  `gorm:"size:32;uniqueIndex;not null" json:"rental_no"`
	UserID       uint                    `gorm:"index;not null" json:"user_id"`
	User         *User                   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	BookingID    uint                    `gorm:"index" json:"booking_id"`
	Booking      *Booking                `gorm:"foreignKey:BookingID" json:"booking,omitempty"`
	EquipmentID  uint                    `gorm:"index;not null" json:"equipment_id"`
	Equipment    *Equipment              `gorm:"foreignKey:EquipmentID" json:"equipment,omitempty"`
	Quantity     int                     `gorm:"not null" json:"quantity"`
	StartDate    string                  `gorm:"size:16" json:"start_date"`
	EndDate      string                  `gorm:"size:16" json:"end_date"`
	Status       constants.RentalStatus  `gorm:"size:16;index;not null" json:"status"`
	ReturnNote   string                  `gorm:"size:255" json:"return_note"`
	CreatedAt    time.Time               `json:"created_at"`
}
