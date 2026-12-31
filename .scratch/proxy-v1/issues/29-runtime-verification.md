# 29: 实际切换后的连续运行验证

**Status:** ready-for-agent

**Blocked by:** [T27 首次授权接管与根条件应用](27-authorized-takeover.md)

**What to build:** 用户可从变更操作看到切换后的连续验证进度，证据缺失时可以补足观察而无需重复加载。

## 验收判据

- [ ] 按实际切换时间起算，立即检查并每 5 秒核实关键运行状态，满 60 秒复查身份、完整配置、材料、预期监听与适用本机选证。
- [ ] 记录每次顺序、时点、间隔与尝试。间隔恰为 10 秒且证据齐全可继续，超过 10 秒、进程重启缺段或关键证据缺失时核清现场后完整重计。
- [ ] 可采纳主控短暂离线期间连续可信的本机记录，写前开始的检查不能证明写后结果，超时或缺工具不得更新启动材料。
- [ ] 无业务流量标未验证，不猜路径、不重放。必查项有疑点用独立连接复核，确认错误立即给出失败依据，完成后新故障仅告警。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [07.13 版本等效与收敛](../spec.md#7-配置变更与并发)，由 [T77](77-revision-equivalence.md) 负责整项验收。
- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [09.04 连续观察与退避](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 8 批。可并行的同批票有 [T17](17-agent-activation.md)、[T28](28-unresolved-local-write.md)、[T53](53-host-batch.md)、[T69](69-redirect-input.md)、[T91](91-key-rotation.md)、[T93](93-restore-generation.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T30](30-recovery-materials.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
