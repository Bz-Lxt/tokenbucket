# tokenbucket

进程内令牌桶：按每秒补充速率和突发容量决定能否拿走一枚令牌。默认时钟为北京时间。

```go
b, _ := tokenbucket.New(10, 2)
if b.Allow() {
    // 放行
}
err := b.Wait(ctx)
```

演示：`go run ./cmd/tokenbucket 5` 打印成功次数。
