package model

import "time"

// Activity 营地活动。
type Activity struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:128;not null" json:"name"`
	ActivityType string    `gorm:"size:32;index;not null" json:"activity_type"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	Location     string    `gorm:"size:128" json:"location"`
	Capacity     int       `gorm:"not null" json:"capacity"`
	Fee          int       `gorm:"not null;default:0" json:"fee"`
	Status       string    `gorm:"size:16;index;not null" json:"status"`
	Description  string    `gorm:"size:500" json:"description"`
	CreatedAt    time.Time `json:"created_at"`
}
