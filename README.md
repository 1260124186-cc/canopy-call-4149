# Canopy Call Observation Service

本地生态声纹观察记录与审核摘要 HTTP 服务。

## 运行

```bash
go run ./cmd/canopy-call
```

服务默认监听 `:8080`，可通过 `CANOPY_CALL_ADDR` 修改。

## API

- `GET /healthz`：健康检查。
- `POST /v1/observations`：提交观察记录。
- `GET /v1/observations`：按站点、状态和时间窗口查询。
- `POST /v1/observations/{id}/review`：审核记录。
- `GET /v1/summary`：获取站点摘要。

## 测试

```bash
go build ./...
go test ./...
```
