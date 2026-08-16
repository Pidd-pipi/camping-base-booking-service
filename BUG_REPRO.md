# BUG 复现说明（camping-base__001）

## Bug 是什么
营位价格计算多处联合失效：住两晚价格多算、三人附加费计算错误、基础人数与附加费语义错位。

## 如何触发
```bash
go test ./internal/service -run 'TestBookingServiceCalculatePrice' -count=1
```

## 错误信息
```
--- FAIL: TestBookingServiceCalculatePrice/two_days_two_persons
    booking_service_test.go:83: price=600, want 400
--- FAIL: TestBookingServiceCalculatePrice/two_days_three_persons
    booking_service_test.go:83: price=600, want 560
```
