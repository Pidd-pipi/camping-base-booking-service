package constants

// messages.go 同时承载前端提示文案、后端返回文案与日志文案。
const (
	MsgOK                  = "ok"
	MsgInvalidRequest      = "请求参数不合法"
	MsgUnauthorized        = "未登录或登录已过期"
	MsgForbidden           = "无权限执行该操作"
	MsgNotFound            = "资源不存在"
	MsgConflict            = "资源状态冲突"
	MsgRateLimited         = "请求过于频繁，请稍后再试"
	MsgInternalError       = "服务器内部错误"
	MsgLoginSuccess        = "登录成功"
	MsgRegisterSuccess     = "注册成功"
	MsgPasswordIncorrect   = "用户名或密码错误"
	MsgCampsiteConflict    = "该营位在所选日期已被占用"
	MsgCapacityFull        = "活动名额已满"
	MsgEquipmentSoldOut    = "装备库存不足"
	MsgBookingCreateSuccess = "预约成功"
	MsgBookingConfirmSuccess = "预约已确认"
	MsgBookingCancelSuccess = "预约已取消"
	MsgCheckInSuccess      = "入住成功"
	MsgCheckOutSuccess     = "退营成功"
	MsgRentalReturnSuccess = "装备已归还"
	MsgRegistrationSuccess = "报名成功"
)
