# 故障复现说明

## 1. 项目与标准命令

项目为 Fieldnote Archive 野外观察记录归档服务。服务默认监听 `:18080`，标准命令为：

```bash
go run ./cmd/server
go build ./...
go test ./...
```

## 2. 环境构建与编译

在项目根目录执行 `go mod download`，随后执行 `go build ./...`。启动服务并准备至少两条不同状态、不同地点的观察记录。

## 3. 故障触发步骤

1. 先请求 `GET /api/observations?site=ridge&status=approved`。
2. 在同一服务实例上去掉 `status`，请求 `GET /api/observations?site=ridge`，比较返回数量。
3. 重新启动或清空数据后，先请求带 `site=ridge` 的列表，再去掉 `site` 请求全部观察记录，比较返回地点范围。

## 4. 实际错误输出

基线实测连续请求分别出现：

```text
expected both records, got 1
expected observations from every site, got 1
```

## 5. 期望行为

每次查询都只能由本次请求携带的 URL 参数决定。省略 `status` 或 `site` 后，不应沿用上一次请求的筛选条件；服务应返回当前查询范围内的全部匹配记录。
