package model

import (
	"time"

	"github.com/ld/campingbase/internal/constants"
)

// Booking 营位预约。
type Booking struct {
	ID           uint                   `gorm:"primaryKey" json:"id"`
	BookingNo    string                 `gorm:"size:32;uniqueIndex;not null" json:"booking_no"`
	UserID       uint                   `gorm:"index;not null" json:"user_id"`
	User         *User                  `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CampsiteID   uint                   `gorm:"index;not null" json:"campsite_id"`
	Campsite     *Campsite              `gorm:"foreignKey:CampsiteID" json:"campsite,omitempty"`
	CheckInDate  string                 `gorm:"size:16;index" json:"check_in_date"`
	CheckOutDate string                 `gorm:"size:16" json:"check_out_date"`
	Persons      int                    `gorm:"not null;default:2" json:"persons"`
	TotalPrice   int                    `gorm:"not null" json:"total_price"`
	Status       constants.BookingStatus `gorm:"size:16;index;not null" json:"status"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}
