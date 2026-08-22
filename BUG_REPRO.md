# 故障复现说明

## 1. 项目与标准命令

项目为 Fieldnote Archive 野外观察记录归档服务。服务默认监听 `:18080`，标准命令为：

```bash
go run ./cmd/server
go build ./...
go test ./...
```

## 2. 环境构建与编译

在项目根目录执行 `go mod download`，随后执行 `go build ./...`。启动服务并先创建一条观察记录，再使用审核 HTTP 接口进行复现。

## 3. 故障触发步骤

1. 启动服务并通过 `POST /api/observations` 创建一条待审核观察记录。
2. 对该记录调用一次 `POST /api/observations/{id}/review`，提交合法审核决定。
3. 不改变记录 ID，再次调用同一审核接口，观察 HTTP 状态码和 JSON 错误信息。

## 4. 实际错误输出

第二次审核基线返回 HTTP `500`，响应体为：

```text
{"error":"review failed: review rejected: observation state conflict"}
```

## 5. 期望行为

第一次审核应成功；同一记录的后续审核应返回 HTTP `409 Conflict`，并保留可读的状态冲突信息。不存在的记录仍应返回明确的未找到响应。
