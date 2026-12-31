# 95: 恢复环境归属与重建 Agent 信任

**Status:** ready-for-agent

**Blocked by:** [T19 Agent 接入 CA 换代和失信处理](19-agent-ca-migration.md)、[T83 旧机风险结案与重新打开](83-decommissioning-closure.md)、[T84 删除已解绑环境与同名重建](84-environment-deletion.md)、[T94 恢复现任总控账号与逐项重新授权](94-restore-authorization.md)

**What to build:** 管理员对照现场重建环境的真实归属、旧机处置和远端接入信任，避免恢复到备份中已失效的绑定。

## 验收判据

- [ ] 按原环境 ID 对照独立证据核实删除、禁用、解绑、换机和成员变化。已删除继续清理，同名不合并，未知不自动启用。
- [ ] 旧机处置可能漏掉结案或重开时保留原判断与缺口，按原绑定复核。无待办不能证明风险消失。
- [ ] 停止信任旧接入 CA，总控显式建立新 CA，全部远端由环境管理员重签一次性接入凭据并核对正式公钥，重登只进入检查。
- [ ] 备份为 A 而实际已换 B 时旧 A 先报到也无权取材料，两机分别核验，当前关系不明均停写，旧风险归原绑定。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [07.05 事务与幂等](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [11.06 落后备份](../spec.md#11-审计与灾难恢复)，由 [T104](104-disaster-drill.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 19 批。可并行的同批票有 [T89](89-audit-retention.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T96](96-environment-unfreeze.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
