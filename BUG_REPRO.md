# BUG 复现说明（camping-base__002）

## Bug 是什么
预约状态机流转多处失效：待确认、已确认、已入住均不能取消，且服务/仓储/处理器协同失效。

## 如何触发
```bash
go test ./internal/constants -run 'TestCanBookingTransition' -count=1
```

## 错误信息
```
--- FAIL: TestCanBookingTransition
    booking_test.go:21: CanBookingTransition(pending,cancelled) = false, want true
```
