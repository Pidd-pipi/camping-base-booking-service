package model

import (
	"time"

	"github.com/ld/campingbase/internal/constants"
)

// Equipment 露营装备。
type Equipment struct {
	// TableName 显式指定表名（equipment 为不可数名词，GORM 默认单数表名）。
	TableNameOverride string `gorm:"-" json:"-"`

	ID          uint                   `gorm:"primaryKey" json:"id"`
	Name        string                 `gorm:"size:128;not null" json:"name"`
	Category    constants.EquipmentCategory `gorm:"size:32;index;not null" json:"category"`
	Stock       int                    `gorm:"not null;default:0" json:"stock"`
	RentalFee   int                    `gorm:"not null" json:"rental_fee"`
	Status      string                 `gorm:"size:16;not null;default:available" json:"status"`
	Description string                 `gorm:"size:255" json:"description"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// TableName 返回表名 equipments（与 database/init.sql 保持一致）。
func (Equipment) TableName() string {
	return "equipments"
}
