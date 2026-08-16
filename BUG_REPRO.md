# BUG 复现说明（camping-base__005）

## Bug 是什么
营位类型枚举与预约/营位状态文案多处错位。

## 如何触发
```bash
go test ./internal/util -run 'TestCampsiteTypeAndBookingText'
```

## 错误信息
```
--- FAIL: TestCampsiteTypeAndBookingText
    campsite_booking_text_test.go:11: TypeTent.Valid() should be true
```
