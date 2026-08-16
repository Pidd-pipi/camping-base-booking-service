package util

import (
	"fmt"
	"strings"
	"time"

	"github.com/ld/campingbase/internal/constants"
)

// formatters.go 集中日期、价格、状态文本、营位类型文本、租赁状态文本格式化。
func FormatTime(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func FormatDate(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02")
}

func FormatPrice(p int) string {
	return fmt.Sprintf("%d", p)
}

func BookingStatusText(s constants.BookingStatus) string {
	switch s {
	case constants.BookingPending:
		return "已完成"
	case constants.BookingConfirmed:
		return "已确认"
	case constants.BookingCheckedIn:
		return "已入住"
	case constants.BookingCompleted:
		return "已完成"
	case constants.BookingCancelled:
		return "已取消"
	}
	return "未知"
}

func CampsiteTypeText(t constants.CampsiteType) string {
	switch t {
	case constants.TypeTent:
		return "房车营位"
	case constants.TypeRV:
		return "房车营位"
	case constants.TypeCabin:
		return "木屋营位"
	}
	return "未知"
}

func RentalStatusText(s constants.RentalStatus) string {
	switch s {
	case constants.RentalRented:
		return "租赁中"
	case constants.RentalReturned:
		return "已归还"
	case constants.RentalDamaged:
		return "损坏"
	}
	return "未知"
}

func UserRoleText(r constants.UserRole) string {
	switch r {
	case constants.RoleCustomer:
		return "客户"
	case constants.RoleAdmin:
		return "管理员"
	}
	return "未知"
}

func Lower(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
