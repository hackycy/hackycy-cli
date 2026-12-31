# 28: 本地写入中断与未决写入核实

**Status:** ready-for-agent

**Blocked by:** [T27 首次授权接管与根条件应用](27-authorized-takeover.md)

**What to build:** 本地执行方获准写入后若结果不明，用户可查询原尝试和待核实原因，只有排除迟到写入风险才能继续。

## 验收判据

- [ ] 最后核权并交接后持久保留下发事实。写入意图无法落盘不得开始，区分开始、发出、结束、读回和结果落盘。
- [ ] 分别在交接后、请求已发、Caddy 已接受和本机结果保存前中断，关联原请求、操作、尝试与审计。
- [ ] 超时、重复读回旧版或相同 ETag 均不能排除风险。未决期间只重试核实，不重发、不回滚、不按等效跳过。
- [ ] 仅在有请求结束、未开始且授权已失效、或执行进程与可能提交的请求均已终止等证据后，由现任执行方重新核实现场。
- [ ] 明确拒绝且旧版保留时停推该失败内容，无须回滚。已加载则接续原操作，不能还原的历史仍为未知，乙可独立执行。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [08.05 恢复与重启证据](../spec.md#8-原子生效与回滚)，由 [T39](39-rollback-outcomes.md) 负责整项验收。
- **协作取证** [09.03 中断与许可](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 8 批。可并行的同批票有 [T17](17-agent-activation.md)、[T29](29-runtime-verification.md)、[T53](53-host-batch.md)、[T69](69-redirect-input.md)、[T91](91-key-rotation.md)、[T93](93-restore-generation.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T32](32-execution-permit.md)、[T38](38-automatic-rollback.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D02 Caddy 证据](../../proxy-control-plane/issues/02-caddy-evidence.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
