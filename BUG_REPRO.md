# 修复前故障复现（Docker）

## 项目与标准命令

项目入口为 `cmd/canopy-call`。当前平台镜像构建命令：

```text
docker build --progress=plain -f benzhi.Dockerfile -t go-canopy-call__016-bug:20260823 .
```

## 环境构建与编译

镜像构建成功；容器内 `go version`、`go build ./...` 和 `go test ./...` 均通过。

## 故障触发步骤

```text
go test ./internal/api -run TestCreateRejectsDurationOverCollectionLimit -count=1
```

## 实际错误输出

```text
POST /v1/observations 对 duration_seconds=3900 返回 201，响应中的 duration_seconds 被改写为 3600。
```

## 期望行为

超过 3600 秒的观察应返回客户端错误，且不应写入观察列表。
