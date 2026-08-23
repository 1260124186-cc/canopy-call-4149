# 修复前故障复现（Docker）

## 项目与标准命令

项目入口为 `cmd/canopy-call`，验证命令为：

```text
go test ./internal/api -run TestListRejectsUnknownStatus -count=1
```

## 期望行为

未知审核状态应在列表接口返回 HTTP 400；合法的 `pending`、`approved`、`rejected` 查询保持原有行为。当前请求以未知状态继续进入存储层，返回 HTTP 200 空数组。
