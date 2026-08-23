# 修复前故障复现（Docker）

```text
go test ./internal/api -run TestListRejectsUnknownStatusInsteadOfDroppingFilter -count=1
```

未知 status=archived 被归一化为空，GET 列表返回200与未筛选记录；期望应拒绝该无效状态。
