# 104: 多环境生命周期与落后备份灾难演练

**Status:** ready-for-agent

**Blocked by:** [T89 审计保留期调整与受保护证据清理](89-audit-retention.md)、[T96 恢复后逐环境核实与解冻](96-environment-unfreeze.md)

**What to build:** 用主控、远端甲乙及甲候选机实测落后备份恢复。业务保持运行，错误绑定、过期授权和旧备份均不能覆盖可信新现场。

## 验收判据

- [ ] 用同名对象复现跨环境引用拒绝、重复接入和复制身份冲突，验证禁用及启用、离线解绑、重新接管、注销同名重建与原审计隔离。
- [ ] 分别选择换机、撤权、删除或旧风险重开之前的备份，含旧机先报到和另一环境 V10 备份落后 V12 现场的组合。
- [ ] 核对新恢复代次、旧凭据失效、现任总控核权、生命周期复核、新 CA 与全部远端重登记，原绑定未决写入和处置缺口保留。
- [ ] 确认一个环境后另一个继续冻结，复测现场变化使确认失效。客户端记录未确认的 V12 持续转发，全局停管期间及恢复后分别核对甲乙证据。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [03.01 身份、生命周期和隔离](../spec.md#3-多环境隔离)　从本地和远端重复登记同一实例，验证不能抢占，切换管理路径先撤旧再启新。跨机同时使用复制的身份须暂停相关写入。用甲引用乙的同名资源应拒绝且不泄露详情。依次验证禁用只读、重新启用先核实、离线解绑后仍可保存但旧任务不能流转、绑定中拒绝删除。解绑后由总控管理员输入名称确认删除，同名重建须有新 ID，不继承授权、材料、任务或历史。原机可能仍在转发，有存量配置时仍拒绝接管。
  - 协作票　[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T54](54-shared-backends.md)、[T79](79-unbind-rebind.md)、[T84](84-environment-deletion.md)、[T96](96-environment-unfreeze.md)
- [ ] **最终验收** [11.06 落后备份](../spec.md#11-审计与灾难恢复)　分别恢复换机、撤权、环境删除或旧机风险重开之前的备份。让旧 Agent 先报到，另一个环境备份为 V10、现场已到 V12。核实恢复代次变化、旧会话和旧接入 CA 失效，运维核实并重置现任总控账号，复核授权与删除事实，重建信任，全部远端重新登记。原绑定的处置缺口须保留。逐环境核对现场和目标并确认，甲恢复时乙可保持冻结，未确认的 V12 继续转发且不得被 V10 覆盖。
  - 协作票　[T83](83-decommissioning-closure.md)、[T84](84-environment-deletion.md)、[T89](89-audit-retention.md)、[T90](90-consistent-backup.md)、[T93](93-restore-generation.md)、[T94](94-restore-authorization.md)、[T95](95-restore-agent-trust.md)、[T96](96-environment-unfreeze.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 开发顺序

- 集成验收，建议第 21 批。可并行的同批票有 [T97](97-replay-boundaries.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
