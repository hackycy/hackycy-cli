# 41: 禁用和重新启用环境

**Status:** ready-for-agent

**Blocked by:** [T33 远端接管、完整验证与结果补报](33-remote-takeover.md)、[T38 首次失败与整版自动回滚](38-automatic-rollback.md)

**What to build:** 环境管理员可暂停环境中的业务编辑及管理写入，并在重新核实现场后解除禁用，不影响已有转发。

## 验收判据

- [ ] 在线、离线均立即禁用。保留绑定、Agent、成员、材料与历史，报到、续期、只读观测和诊断仍允许。
- [ ] 禁止业务编辑和新下发，包括自动重试、补写和回滚。已下发的写入继续追查，不能宣称取消。
- [ ] 启用前核对实例、运行配置、证书有效期、未完成操作和其他限制，仅解除禁用，不能复活旧人工确认。
- [ ] 页面和 API 均展示最近核实时间、当前未知、各项暂停及可用动作。未满足条件不自动追赶。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [02.03 撤权时点](../spec.md#2-用户与权限)，由 [T43](43-authorization-at-dispatch.md) 负责整项验收。
- **协作取证** [03.01 身份、生命周期和隔离](../spec.md#3-多环境隔离)，由 [T104](104-disaster-drill.md) 负责整项验收。
- **协作取证** [07.12 漂移与确认失效](../spec.md#7-配置变更与并发)，由 [T78](78-drift-recovery.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 12 批。可并行的同批票有 [T34](34-offline-reconciliation.md)、[T39](39-rollback-outcomes.md)、[T42](42-management-path-switch.md)、[T46](46-custom-paths.md)、[T49](49-backend-tls.md)、[T62](62-endpoint-verification.md)、[T71](71-redirect-responses.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T43](43-authorization-at-dispatch.md)、[T78](78-drift-recovery.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
