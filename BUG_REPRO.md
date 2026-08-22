# 故障复现说明

## 1. 项目与标准命令

项目为 Fieldnote Archive 野外观察记录归档服务。服务默认监听 `:18080`，标准命令为：

```bash
go run ./cmd/server
go build ./...
go test ./...
```

## 2. 环境构建与编译

在项目根目录执行 `go mod download`，随后执行 `go build ./...`。启动服务后直接请求一个尚未建立观察记录的地点摘要。

## 3. 故障触发步骤

1. 启动服务，不为目标地点创建任何观察记录。
2. 请求 `GET /api/summaries/unknown-site`。
3. 观察服务响应以及服务进程是否仍可继续处理请求。

## 4. 实际错误输出

基线请求触发：

```text
panic: assignment to entry in nil map
```

客户端无法得到稳定的 HTTP 未找到响应。

## 5. 期望行为

未知地点摘要应安全返回 HTTP `404 Not Found` 和可读错误信息，服务进程不得因该请求 panic；已有地点的摘要仍应正常返回。
