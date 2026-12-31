# 39: 回滚受阻、回执丢失与恢复证据

**Status:** ready-for-agent

**Blocked by:** [T31 无管理进程的独立启动检查](31-independent-startup.md)、[T33 远端接管、完整验证与结果补报](33-remote-takeover.md)、[T38 首次失败与整版自动回滚](38-automatic-rollback.md)

**What to build:** 在自动恢复途中遇到依赖、授权、冲突或证据异常时，用户可区分恢复受阻、回滚失败、结果待核实和确实已恢复。

## 验收判据

- [ ] 依赖缺失、过期、已知吊销或隔离不兼容时写前受阻，禁止拼装和递归回滚。失联无法核权时保留等待原因。
- [ ] 恢复写遇 412 停止重读，确认手改保留现场转漂移。恢复加载拒绝或复核明确失败时告警停写，保留原失败。
- [ ] 丢回执后区分能证明写回已执行与只能证明 V10 正常重启的记录，不重复写，历史无法确认时明确显示未知。
- [ ] 只有实际写回且恢复验证通过才记回滚成功。没有新可比业务证据时显示配置已恢复、转发待核实。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [08.05 恢复与重启证据](../spec.md#8-原子生效与回滚)　丢弃回滚回执，再分别提供可证明已写回的执行记录、仅可证明正常从 V10 重启的记录。前者须经恢复验证才能报告回滚成功，后者仅记录实际启动来源，无法确定的回滚结果保留未知，均不重复写回。另测回滚加载被拒或恢复验证明确失败，显示「回滚失败」、暂停并告警。依赖缺失或不完整时在写回前报告「恢复受阻」，不拼接材料或自动尝试更老版本。
  - 协作票　[T28](28-unresolved-local-write.md)、[T31](31-independent-startup.md)、[T33](33-remote-takeover.md)、[T38](38-automatic-rollback.md)
- **协作取证** [08.04 恢复异常与人工动作](../spec.md#8-原子生效与回滚)，由 [T103](103-recovery-failures.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 12 批。可并行的同批票有 [T34](34-offline-reconciliation.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T46](46-custom-paths.md)、[T49](49-backend-tls.md)、[T62](62-endpoint-verification.md)、[T71](71-redirect-responses.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T103](103-recovery-failures.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D02 Caddy 证据](../../proxy-control-plane/issues/02-caddy-evidence.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
