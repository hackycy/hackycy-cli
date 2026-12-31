# 101: 真实公网签发与入口信任验收

**Status:** ready-for-agent

**Blocked by:** [T66 部分就绪、失败重试与独立续期](66-acme-renewal.md)

**What to build:** 使用有权控制的公网测试域名，独立证明公共 CA 挑战与签发、实例选证、客户端入口信任和实际业务响应。

## 验收判据

- [ ] 记录公网精确名、解析位置、CA 测试环境、实例与独立存储，确认外部 HTTP-01 经 80 或 TLS-ALPN-01 经 443 到达预期机器且 CA 出站可用。
- [ ] 分别记录真实签发结果及失败范围、本机 SNI 全新握手与证书身份，不能用隔离 ACME 模拟结果替代公网实测。
- [ ] 再使用检查客户端信任的证书实测真实入口的名称、链、有效性和信任，用独立客户端核对业务响应。测试 CA 的签发成功不证明浏览器信任。
- [ ] 按每个域名、观测位置与时间分别留证，缺失公网条件保持待验，不能将部分通过扩展为整组通过。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [06.07 真实公网验证](../spec.md#6-https-与信任管理)　发布前用自有公网测试域名与公共 CA 测试环境核对 DNS、外部挑战通路及实际签发。另用客户端信任的证书验证真实入口信任。逐域名分别记录签发、本机选证、入口验证和业务响应。
  - 协作票　[T62](62-endpoint-verification.md)、[T65](65-automatic-https.md)、[T66](66-acme-renewal.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 开发顺序

- 集成验收，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
