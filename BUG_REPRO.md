# 修复前故障复现（Docker）

## 故障触发步骤

```text
go test ./internal/api -run TestCreateRejectsBlankSpeciesInsteadOfFallback -count=1
```

## 实际错误输出

```text
POST /v1/observations 对空白 species 返回 201，并将 species 保存为 unidentified。
```

## 期望行为

空白物种应返回客户端错误且不能进入观察列表。
