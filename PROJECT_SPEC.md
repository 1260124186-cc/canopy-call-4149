# Canopy Call Observation Service

## 项目目标
Canopy Call 是一个面向野外生态调查团队的本地 Go HTTP 服务，用于接收鸟类声纹观察记录、维护审核状态、计算站点摘要，并导出适合后续研究的稳定数据。项目不依赖外部服务，运行时数据保存在内存中，便于在野外临时部署和复盘。

## 用户角色
- 采样员：提交一次声纹观察及环境元数据。
- 审核员：确认记录是否可用于研究，并留下审核备注。
- 研究员：查看时间窗口内的站点摘要和物种分布。

## 核心实体
Observation 表示一次声纹观察，包含站点、物种、时间、置信度、持续时间和审核状态；Review 表示审核动作；SiteSummary 表示窗口聚合结果。

## 业务流程
1. ingest-observation：采样员通过 POST /v1/observations 提交记录，服务校验字段、规范化物种名称、保存记录并返回 id。
2. review-observation：审核员通过 POST /v1/observations/{id}/review 更新审核状态和备注，服务记录状态变化并返回最新记录。
3. summarize-site：研究员通过 GET /v1/summary?site=...&from=...&to=... 获取窗口内已审核记录的数量、物种计数和平均置信度。
4. export-window：研究员通过 GET /v1/observations?site=...&status=... 获取可复核的记录列表，服务返回稳定排序结果。

## 状态与规则
新记录状态为 pending；审核状态只能是 approved 或 rejected。只有 approved 记录进入摘要。置信度必须在 0 到 1 之间，持续时间必须为正数，站点和物种不能为空。时间窗口为左闭右开。

## 接口与验证
GET /healthz 返回服务状态。POST /v1/observations、POST /v1/observations/{id}/review 和 GET /v1/summary 是核心 API。正常路径、无效字段、审核后聚合、时间边界和并发读写由测试覆盖。
