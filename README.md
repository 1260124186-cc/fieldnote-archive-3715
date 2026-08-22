# Fieldnote Archive

面向野外调查团队的本地生态观察记录归档服务，支持采集、审核、筛选和地点摘要。采集员提交 Observation，审核员处理 Review，研究协调员读取查询结果和 Summary。

## 目录结构
- `cmd/server`：HTTP 服务入口。
- `internal/domain`：观察记录、状态和规则。
- `internal/store`：线程安全的内存存储与索引。
- `internal/ingest`：提交请求的输入处理。
- `internal/review`：审核状态流转。
- `internal/query`：筛选和摘要读取。
- `internal/httpapi`：路由、JSON 编解码和错误响应。
- `internal/catalog`：调查协议元数据与运行时诊断信息。

## 运行
```bash
go run ./cmd/server
```
服务默认监听 `:18080`，可通过 `FIELDNOTE_ADDR` 修改。

## API
- `GET /healthz`
- `POST /api/observations`
- `POST /api/observations/{id}/review`
- `GET /api/observations?site=...&status=...`
- `GET /api/summaries/{site}`

## 构建与测试
```bash
go build ./...
go test ./...
```
