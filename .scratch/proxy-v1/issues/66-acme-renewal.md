# 66: 部分就绪、失败重试与独立续期

**Status:** ready-for-agent

**Blocked by:** [T33 远端接管、完整验证与结果补报](33-remote-takeover.md)、[T65 自动 HTTPS 离线筛选与首次签发](65-automatic-https.md)

**What to build:** 用户能逐域名区分部分就绪、失败重试和临期风险，即使两端管理进程离线，已运行的 Caddy 仍可独立续期。

## 验收判据

- [ ] 隔离 ACME 环境让一域成功一域失败，修复挑战后由 Caddy 重试。停用不转发新业务但仍续期，删除或转仅 HTTP 在生效后停止相应管理。
- [ ] 保持签发通路和存储独立可用，停止管理进程，验证自动续期。重连核实身份、在途操作和实际新握手，正常换指纹不建版、不判漂移。
- [ ] 另让续期失败后恢复或持续至过期。显示原因、最近尝试与在用有效期，过期不借证或降级，失联只按最后已知期限提醒。
- [ ] 剩余超过 30 天正常，恰好 30 天提醒，恰好 7 天高风险，到期不可用。无确切签发时间时仅记录出现变化的可知区间。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [06.03 部分就绪和到期](../spec.md#6-https-与信任管理)　离线保存多域名 Host。日常用隔离 ACME 服务让一域成功一域失败，再修复验证通路。核对部分就绪、失败原因和重试。停用保留续期，删除解除相应自动管理。主控和 Agent 失联时让 Caddy 正常续期，重连后更新证据。分别跨过剩余 30 天、7 天和到期点，恰好 30 天提醒、7 天高风险、过期不可用。
  - 协作票　[T33](33-remote-takeover.md)、[T62](62-endpoint-verification.md)、[T65](65-automatic-https.md)
- [ ] **最终验收** [06.04 续期失败](../spec.md#6-https-与信任管理)　另从已取得且仍有效的自动证书开始，让隔离 ACME 服务暂时拒绝续期。核对失败原因、最近尝试时间、在用证书有效期和当前转发。恢复签发后由 Caddy 重试，新握手核实续期成功，不能因此建版或判定漂移。另一分支持续失败至过期，不得降级到明文或改用其他证书。失联时按最后已知到期时间提醒，标明观测时间与当前未知，重连后再核实实际选证。
  - 协作票　[T62](62-endpoint-verification.md)、[T65](65-automatic-https.md)
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.07 真实公网验证](../spec.md#6-https-与信任管理)，由 [T101](101-public-acme.md) 负责整项验收。
- **协作取证** [09.02 乱序观测](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。

## 对应用户故事

- [故事 25](../spec.md#配置提交与访问)　作为只读者，我希望从部分就绪的 Host 查到具体域名、本机选证和入口验证，以便分清签发、解析和信任问题。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T37](37-offline-emergency-recovery.md)、[T48](48-forwarding-rewrite.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)、[T84](84-environment-deletion.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T99](99-caddy-compatibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.7 用户 API](../spec.md#47-用户-api) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
