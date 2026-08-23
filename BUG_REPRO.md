# 修复前故障复现（Docker）

## 项目与标准命令

项目入口为 `cmd/canopy-call`。在当前机器上使用 Docker 当前平台 `linux/arm64`，镜像构建命令为：

```text
docker build --progress=plain -f benzhi.Dockerfile -t go-canopy-call__007-bug:20260823 .
```

## 故障触发步骤

```text
go test ./internal/api -run TestRejectReviewRequiresNote -count=1
```

## 期望行为

对 `rejected` 状态，空备注或仅空白字符应返回 HTTP 400；包含实际原因的备注应正常完成审核。现状因默认审核策略关闭了拒绝备注要求，空白备注返回 HTTP 200。
