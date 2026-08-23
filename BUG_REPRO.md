# 修复前故障复现（Docker）

## 项目与标准命令

项目入口为 `cmd/canopy-call`。在当前机器上使用 Docker 当前平台 `linux/arm64`，镜像构建命令为：

```text
docker build --progress=plain -f benzhi.Dockerfile -t go-canopy-call__006-bug:20260823 .
```

## 环境构建与编译

镜像构建成功；容器内 `go version`、`go build ./...` 和 `go test ./...` 均通过。

## 故障触发步骤

执行以下定向触发命令：

```text
go test ./internal/api -run TestObservationWindowExcludesEndBoundary -count=1
```

## 实际错误输出

```text
--- FAIL: TestObservationWindowExcludesEndBoundary (0.00s)
    window_boundary_regression_test.go:42: rows=[{"id":"obs-000001","site":"N1","species":"Parus major","observed_at":"2026-01-01T00:00:00Z","confidence":0.8,"duration_seconds":10,"status":"approved","review_note":"ok","revision":2},{"id":"obs-000002","site":"N1","species":"Parus major","observed_at":"2026-01-02T00:00:00Z","confidence":0.8,"duration_seconds":10,"status":"approved","review_note":"ok","revision":2}]
FAIL
FAIL	example.com/canopy-call/internal/api	0.279s
FAIL
```

## 期望行为

结束时刻的记录应被排除，列表和摘要都应只返回左闭右开时间窗口内的观察记录。
