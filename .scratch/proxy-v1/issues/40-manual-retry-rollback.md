# 40: 手动重试与主动回滚

**Status:** ready-for-agent

**Blocked by:** [T38 首次失败与整版自动回滚](38-automatic-rollback.md)

**What to build:** 环境管理员可选择重试当前期望，或预览同环境历史版并作为新期望主动回滚，操作记录能区分两种意图。

## 验收判据

- [ ] POST /retries 指明当前期望与关联失败操作，受理 202 并新建请求和操作，沿用版本。条件过旧 412，条件有效却指定旧目标 409 target_superseded。
- [ ] 仅改名也可明确手动重试，全部验证成功后解除对应停推，原失败和重试关联可查。
- [ ] POST /rollbacks 复核历史生成结果、当前构建、材料有效性与影响，管理员确认后 201 创建新期望版本，禁止跨环境恢复。
- [ ] 下发前重核人工确认，失效后新期望仍须现任管理员核对。原请求重送不重复执行，临时自动重试只新建尝试。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [02.03 撤权时点](../spec.md#2-用户与权限)，由 [T43](43-authorization-at-dispatch.md) 负责整项验收。
- **协作取证** [07.05 事务与幂等](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [08.04 恢复异常与人工动作](../spec.md#8-原子生效与回滚)，由 [T103](103-recovery-failures.md) 负责整项验收。
- **协作取证** [11.02 审计中断](../spec.md#11-审计与灾难恢复)，由 [T87](87-audit-interruption.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 33](../spec.md#故障恢复与追溯)　作为环境管理员，我希望区分重送、自动重试、手动重试与主动回滚，以便知道哪一步会创建新版本。

## 开发顺序

- 功能开发，建议第 11 批。可并行的同批票有 [T33](33-remote-takeover.md)、[T36](36-startup-file-anomaly.md)、[T45](45-http-websocket.md)、[T61](61-existing-certificate.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T43](43-authorization-at-dispatch.md)、[T87](87-audit-interruption.md)、[T97](97-replay-boundaries.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
