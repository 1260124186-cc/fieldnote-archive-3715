# Fieldnote Archive

## 项目目标
Fieldnote Archive 是一个面向野外调查团队的本地 HTTP 服务，用于接收、整理、审核和汇总生态观察记录。服务不依赖外部系统，适合在没有稳定网络的队伍驻地中运行。

## 用户角色
- 采集员：提交观察记录并补充地点、物种和环境信息。
- 审核员：检查记录的完整性，批准或退回需要补充的记录。
- 研究协调员：按地点和状态查询记录，生成阶段性摘要。

## 核心实体
- Observation：一次观察，包含地点、物种、观察时间、数量和备注。
- Site：调查地点及其区域标签。
- Review：审核动作、审核人和意见。
- Summary：按地点聚合的记录数量与物种覆盖情况。

## 业务流程
1. ingest-observation：采集员通过 POST /api/observations 提交记录；服务校验字段、规范化标签并持久化为 pending 状态；缺少地点或观察时间时返回 400。
2. review-observation：审核员通过 POST /api/observations/{id}/review 审核记录；服务检查状态、保存审核意见并将记录转为 approved 或 needs_changes；重复审核返回冲突错误。
3. query-observations：研究协调员通过 GET /api/observations?site=...&status=... 查询记录；服务使用地点索引和状态过滤返回稳定排序的结果。
4. summarize-observations：研究协调员通过 GET /api/summaries/{site} 获取地点摘要；服务读取记录、聚合物种数量并返回摘要版本和更新时间。

## 状态与规则
新记录为 pending；审核通过后为 approved，退回后为 needs_changes。approved 记录不能再次被普通审核覆盖。数量必须为正数，时间必须是 RFC3339，地点和物种名称不能为空。摘要只统计 approved 记录。

## 接口与验证
- GET /healthz：返回服务状态和版本。
- POST /api/observations：创建观察。
- POST /api/observations/{id}/review：执行审核。
- GET /api/observations：按地点和状态查询。
- GET /api/summaries/{site}：读取地点摘要。
- `go test ./...` 覆盖领域校验、存储并发安全、审核状态机、查询和 HTTP 编解码。
