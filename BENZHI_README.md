# fieldnote-archive__006 Docker 交付说明

## 项目概览
- 面向野外调查团队的本地生态观察记录归档服务，支持采集、审核、筛选和地点摘要。采集员提交 Observation，审核员处理 Review，研究协调员读取查询结果和 Summary。
- Go module: `example.com/fieldnote-archive`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh fieldnote-archive__006-benzhi linux/amd64
docker run --rm -it fieldnote-archive__006-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18080`
