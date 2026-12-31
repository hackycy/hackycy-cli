# 80: 候选机检查与普通、强制换机

**Status:** ready-for-agent

**Blocked by:** [T65 自动 HTTPS 离线筛选与首次签发](65-automatic-https.md)、[T68 远端材料交付与证书文件异常修复](68-remote-certificate-repair.md)、[T79 离线解绑与重新接管](79-unbind-rebind.md)

**What to build:** 环境管理员可检查候选机、取消或确认换机，旧机失联时可在明确风险后强制换机，保持原环境身份和业务意图。

## 验收判据

- [ ] 候选机仅登记和只读检查，展示两机、配置、缺件、域名证书、挑战流量与中断风险。不提前交付私钥或申请证书，取消不动原绑定。
- [ ] 普通换机明确确认，强制换机记录原因和二次确认，均须核实新机。先撤旧再启新，更新代次，旧写入留原绑定。
- [ ] 保留环境 ID、名称、授权、资源、期望和历史，新远端使用新身份，重新按最新期望生成任务，应用失败不复活原绑定。
- [ ] 已有证书复用仅按指定版本、域名和本次持钥风险确认，自动证书由新机独立开户和申请，旧自动私钥与 ACME 账户不迁移。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [10.01 先撤旧再启新](../spec.md#10-换机与旧机处置)　让旧机失联，候选机只读检查，不得提前获私钥或申请证书。确认原因并二次确认后保留环境 ID，先撤旧再激活新绑定、更新代次。新机按最新期望独立申请自动证书，或在确认复用风险后接收指定已有证书。新机应用失败也不恢复旧绑定。
  - 协作票　[T42](42-management-path-switch.md)、[T65](65-automatic-https.md)、[T68](68-remote-certificate-repair.md)、[T79](79-unbind-rebind.md)
- **协作取证** [10.02 流量、停服和材料](../spec.md#10-换机与旧机处置)，由 [T83](83-decommissioning-closure.md) 负责整项验收。
- **协作取证** [10.03 结案与重开](../spec.md#10-换机与旧机处置)，由 [T83](83-decommissioning-closure.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 16 批。可并行的同批票有 [T52](52-forwarding-attribution.md)、[T59](59-build-migration.md)、[T75](75-redirect-fragments.md)、[T87](87-audit-interruption.md)、[T92](92-material-retention.md)、[T98](98-batch-parity.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T81](81-traffic-cutover.md)、[T82](82-former-instance-materials.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
