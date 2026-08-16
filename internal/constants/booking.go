package constants

// BookingStatus 营位预约状态枚举，前后端共享定义（frontend/src/constants/booking.ts 对应实现）。
type BookingStatus string

const (
	BookingPending   BookingStatus = "pending"
	BookingConfirmed BookingStatus = "confirmed"
	BookingCheckedIn BookingStatus = "checked_in"
	BookingCompleted BookingStatus = "completed"
	BookingCancelled BookingStatus = "cancelled"
)

func (s BookingStatus) Valid() bool {
	switch s {
	case BookingPending, BookingConfirmed, BookingCheckedIn, BookingCompleted, BookingCancelled:
		return true
	}
	return false
}

// BookingStatusFlow 预约状态机：新增状态值需同步前端 constants、按钮显隐、日志模板、错误码、formatters。
// pending/confirmed/checked_in 均可取消；completed 为终态不可取消；cancelled 为终态。
var BookingStatusFlow = map[BookingStatus][]BookingStatus{
	BookingPending:   {BookingConfirmed, BookingCancelled},
	BookingConfirmed: {BookingCheckedIn, BookingCancelled},
	BookingCheckedIn: {BookingCompleted, BookingCancelled},
	BookingCompleted: {},
	BookingCancelled: {},
}

func CanBookingTransition(from, to BookingStatus) bool {
	for _, next := range BookingStatusFlow[from] {
		if next == to {
			return true
		}
	}
	return false
}
