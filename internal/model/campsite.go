package model

import (
	"time"

	"github.com/ld/campingbase/internal/constants"
)

// Campsite 营位：GIS 地图坐标展示，支持设施 JSON（power/water/campfire）。
type Campsite struct {
	ID             uint                  `gorm:"primaryKey" json:"id"`
	Name           string                `gorm:"size:128;not null" json:"name"`
	AreaType       constants.CampsiteType `gorm:"size:16;index;not null" json:"area_type"`
	Area           string                `gorm:"size:64" json:"area"`
	DailyPrice     int                   `gorm:"not null" json:"daily_price"`
	ExtraPersonFee int                   `gorm:"not null;default:0" json:"extra_person_fee"`
	Facilities     string                `gorm:"type:text" json:"facilities"`
	X              int                   `json:"x"`
	Y              int                   `json:"y"`
	Status         constants.CampsiteStatus `gorm:"size:16;index;not null" json:"status"`
	Photos         string                `gorm:"type:text" json:"photos"`
	Description    string                `gorm:"size:500" json:"description"`
	CreatedAt      time.Time             `json:"created_at"`
	UpdatedAt      time.Time             `json:"updated_at"`
}
