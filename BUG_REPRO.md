# 修复前故障复现（Docker）

```text
go test ./internal/api -run TestReviewRejectsUnknownStatusWithoutClosingObservation -count=1
```

未知 status=deferred 返回200并将观察记录关闭为 rejected；期望返回400且状态仍为pending。
