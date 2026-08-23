# 修复前故障复现

验证命令：`go test ./internal/api -run TestReviewMissingObservationReturnsNotFound -count=1`

不存在的观察 ID 应返回 404，当前因错误包装丢失而返回 400。
