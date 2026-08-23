# canopy-call__010 Docker 交付说明

## 项目概览
- 本地生态声纹观察记录与审核摘要 HTTP 服务。
- Go module: `example.com/canopy-call`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/canopy-call
```

## Docker 构建

```bash
./build_benzhi_docker.sh canopy-call__010-benzhi linux/amd64
docker run --rm -it canopy-call__010-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`
