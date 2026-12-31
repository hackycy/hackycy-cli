# 84: 删除已解绑环境与同名重建

**Status:** ready-for-agent

**Blocked by:** [T79 离线解绑与重新接管](79-unbind-rebind.md)

**What to build:** 总控管理员能永久注销已解绑环境，在同名重建后仍按原身份查必要审计和追加旧机处置。

## 验收判据

- [ ] 拒绝删除仍有绑定的环境。解绑后仅总控可输入真实名称二次确认，即使旧机离线也能在控制面生效。
- [ ] 移出可见列表，撤销授权和接入凭据，取消待执行任务，清理在线业务、可用版本、敏感材料及环境数据密钥，不提供回收站。
- [ ] 原 ID、名称及必要脱敏审计按留期保存，已删除环境的查阅和追加处置仅总控可用，不能据记录恢复权限或配置。
- [ ] 同名重建获得新 ID，旧授权、任务、历史、材料不继承。说明未决风险和主机或备份副本可能仍在，删除不停止原机业务。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [03.01 身份、生命周期和隔离](../spec.md#3-多环境隔离)，由 [T104](104-disaster-drill.md) 负责整项验收。
- **协作取证** [11.03 四种身份](../spec.md#11-审计与灾难恢复)，由 [T86](86-audit-visibility.md) 负责整项验收。
- **协作取证** [11.04 紧急阻断与保留期](../spec.md#11-审计与灾难恢复)，由 [T89](89-audit-retention.md) 负责整项验收。
- **协作取证** [11.06 落后备份](../spec.md#11-审计与灾难恢复)，由 [T104](104-disaster-drill.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T37](37-offline-emergency-recovery.md)、[T48](48-forwarding-rewrite.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T86](86-audit-visibility.md)、[T95](95-restore-agent-trust.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
