package model

import "time"

// ActivityRegistration 活动报名。
type ActivityRegistration struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index;not null" json:"user_id"`
	User       *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ActivityID uint      `gorm:"index;not null" json:"activity_id"`
	Activity   *Activity `gorm:"foreignKey:ActivityID" json:"activity,omitempty"`
	RegisterNo string    `gorm:"size:32;uniqueIndex;not null" json:"register_no"`
	Status     string    `gorm:"size:16;not null;default:registered" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}
