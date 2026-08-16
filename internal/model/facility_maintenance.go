package model

import "time"

// FacilityMaintenance 设施维修记录。
type FacilityMaintenance struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CampsiteID uint      `gorm:"index;not null" json:"campsite_id"`
	Campsite   *Campsite `gorm:"foreignKey:CampsiteID" json:"campsite,omitempty"`
	Reason     string    `gorm:"size:255" json:"reason"`
	StartDate  string    `gorm:"size:16" json:"start_date"`
	EndDate    string    `gorm:"size:16" json:"end_date"`
	Status     string    `gorm:"size:16;not null;default:scheduled" json:"status"`
	Remark     string    `gorm:"size:255" json:"remark"`
	CreatedAt  time.Time `json:"created_at"`
}
