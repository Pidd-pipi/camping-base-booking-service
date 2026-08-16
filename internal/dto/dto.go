package dto

import (
	"time"

	"github.com/ld/campingbase/internal/constants"
)

// RegisterRequest 注册请求。
type RegisterRequest struct {
	Username string             `json:"username" binding:"required,min=3,max=64"`
	Password string             `json:"password" binding:"required,min=6,max=64"`
	Nickname string             `json:"nickname" binding:"max=64"`
	Phone    string             `json:"phone" binding:"max=32"`
	Role     constants.UserRole `json:"role"`
}

// LoginRequest 登录请求。
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应。
type LoginResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

// UpdateProfileRequest 修改资料请求。
type UpdateProfileRequest struct {
	Nickname string `json:"nickname" binding:"max=64"`
	Avatar   string `json:"avatar" binding:"max=255"`
	Phone    string `json:"phone" binding:"max=32"`
}

// ListQuery 分页参数。
type ListQuery struct {
	Page     int `form:"page" binding:"omitempty,min=1"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=200"`
}

// 默认分页参数：页码从 1 开始，每页 20 条。
const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 200
)

func (q *ListQuery) Normalize() {
	if q.Page <= 0 {
		q.Page = DefaultPage
	}
	if q.PageSize <= 0 || q.PageSize > MaxPageSize {
		q.PageSize = DefaultPageSize
	}
}

// CampsiteCreateRequest 营位创建请求。
type CampsiteCreateRequest struct {
	Name           string                  `json:"name" binding:"required,max=128"`
	AreaType       constants.CampsiteType  `json:"area_type" binding:"required"`
	Area           string                  `json:"area" binding:"max=64"`
	DailyPrice     int                     `json:"daily_price" binding:"required,min=1"`
	ExtraPersonFee int                     `json:"extra_person_fee"`
	Facilities     string                  `json:"facilities"`
	Photos         string                  `json:"photos"`
	Description    string                  `json:"description" binding:"max=500"`
	X              int                     `json:"x"`
	Y              int                     `json:"y"`
}

// CampsiteUpdateRequest 营位更新请求。
type CampsiteUpdateRequest struct {
	Name           string                  `json:"name" binding:"max=128"`
	AreaType       constants.CampsiteType  `json:"area_type"`
	Area           string                  `json:"area" binding:"max=64"`
	DailyPrice     int                     `json:"daily_price" binding:"min=1"`
	ExtraPersonFee int                     `json:"extra_person_fee"`
	Facilities     string                  `json:"facilities"`
	Photos         string                  `json:"photos"`
	Description    string                  `json:"description" binding:"max=500"`
	X              int                     `json:"x"`
	Y              int                     `json:"y"`
}

// CampsiteStatusRequest 营位状态变更请求。
type CampsiteStatusRequest struct {
	Status constants.CampsiteStatus `json:"status" binding:"required"`
}

// BookingCreateRequest 预约创建请求。
type BookingCreateRequest struct {
	CampsiteID  uint   `json:"campsite_id" binding:"required"`
	CheckInDate string `json:"check_in_date" binding:"required"`
	CheckOutDate string `json:"check_out_date" binding:"required"`
	Persons     int    `json:"persons" binding:"required,min=1"`
}

// PriceRequest 价格试算请求。
type PriceRequest struct {
	CampsiteID  uint   `json:"campsite_id" binding:"required"`
	CheckInDate string `json:"check_in_date" binding:"required"`
	CheckOutDate string `json:"check_out_date" binding:"required"`
	Persons     int    `json:"persons" binding:"required,min=1"`
}

// EquipmentCreateRequest 装备创建请求。
type EquipmentCreateRequest struct {
	Name        string                       `json:"name" binding:"required,max=128"`
	Category    constants.EquipmentCategory  `json:"category" binding:"required"`
	Stock       int                          `json:"stock" binding:"min=0"`
	RentalFee   int                          `json:"rental_fee" binding:"required,min=1"`
	Description string                       `json:"description" binding:"max=255"`
}

// EquipmentUpdateRequest 装备更新请求。
type EquipmentUpdateRequest struct {
	Name        string                       `json:"name" binding:"max=128"`
	Category    constants.EquipmentCategory  `json:"category"`
	Stock       int                          `json:"stock" binding:"min=0"`
	RentalFee   int                          `json:"rental_fee" binding:"min=1"`
	Status      string                       `json:"status" binding:"max=16"`
	Description string                       `json:"description" binding:"max=255"`
}

// RentalCreateRequest 租赁单创建请求。
type RentalCreateRequest struct {
	BookingID   uint   `json:"booking_id" binding:"required"`
	EquipmentID uint   `json:"equipment_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,min=1"`
	StartDate   string `json:"start_date" binding:"required"`
	EndDate     string `json:"end_date" binding:"required"`
}

// ReturnRentalRequest 归还请求。
type ReturnRentalRequest struct {
	Note string `json:"note" binding:"max=255"`
}

// ActivityCreateRequest 活动创建请求。
type ActivityCreateRequest struct {
	Name         string    `json:"name" binding:"required,max=128"`
	ActivityType string    `json:"activity_type" binding:"required,max=32"`
	Location     string    `json:"location" binding:"max=128"`
	Capacity     int       `json:"capacity" binding:"required,min=1"`
	Fee          int       `json:"fee"`
	StartTime    time.Time `json:"start_time" binding:"required"`
	EndTime      time.Time `json:"end_time" binding:"required"`
	Description  string    `json:"description" binding:"max=500"`
}

// ActivityUpdateRequest 活动更新请求。
type ActivityUpdateRequest struct {
	Name         string    `json:"name" binding:"max=128"`
	ActivityType string    `json:"activity_type" binding:"max=32"`
	Location     string    `json:"location" binding:"max=128"`
	Capacity     int       `json:"capacity" binding:"min=1"`
	Fee          int       `json:"fee"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	Status       string    `json:"status" binding:"max=16"`
	Description  string    `json:"description" binding:"max=500"`
}

// MaintenanceCreateRequest 维修创建请求。
type MaintenanceCreateRequest struct {
	CampsiteID uint   `json:"campsite_id" binding:"required"`
	Reason     string `json:"reason" binding:"required,max=255"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	Remark     string `json:"remark" binding:"max=255"`
}

// MaintenanceUpdateRequest 维修更新请求。
type MaintenanceUpdateRequest struct {
	Reason    string `json:"reason" binding:"max=255"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Status    string `json:"status" binding:"max=16"`
	Remark    string `json:"remark" binding:"max=255"`
}
