# 修复前故障复现（Docker）

## 项目与标准命令
- 环境：官方 `golang:1.26.2` 容器，当前平台 `linux/arm64`。
- 构建：`docker build -f benzhi.Dockerfile .`
- 容器内构建：`go build ./...`（通过）。
- 容器内全量测试：`go test ./...`（通过；验证测试不在模型工作区）。

## 故障触发步骤
在包含初始故障的环境中执行：
```text
go test ./internal/api -run TestCSVWithCharsetAndBOMIsAccepted -count=1
```

## 实际错误输出
```text
--- FAIL: TestCSVWithCharsetAndBOMIsAccepted (0.00s)
    csv_test.go:18: CSV with charset/BOM rejected: code=400 body={"error":"invalid json"}
FAIL
FAIL	example.com/canopy-call/internal/api	0.434s
FAIL
```

## 期望行为
带标准参数的 CSV 请求和 UTF-8 BOM 应能被导入接口识别并创建观察记录。
