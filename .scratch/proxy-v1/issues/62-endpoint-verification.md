# 62: 本机选证与入口验证分列

**Status:** ready-for-agent

**Blocked by:** [T61 选用已有证书与强制 HTTPS](61-existing-certificate.md)

**What to build:** 用户能判断指定环境的 Caddy 实际出示哪张证书，以及从主控网络访问域名时证书是否匹配和可信。

## 验收判据

- [ ] 执行方直达当前实例以目标 SNI 发起全新握手，排除复用。通配选未被精确项占用的代表名，重叠精确名另验。
- [ ] 主控从自身位置按域名核验入口版本、名称、有效期和信任，匹配与信任分别展示。指向旧机、未知、不可达和不信任分开报告。
- [ ] 逐域名列期望与在用版本、指纹、签发机构、域名、期限、检查位置和时间。签发、部署、续期、选证、入口和路径业务结果分列。
- [ ] 失联保留最近证据并标当前未知。入口异常不能推断本机出错，不能将一个网络位置的结论外推给其他客户端。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [06.01 离线筛选与覆盖](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.03 部分就绪和到期](../spec.md#6-https-与信任管理)，由 [T66](66-acme-renewal.md) 负责整项验收。
- **协作取证** [06.04 续期失败](../spec.md#6-https-与信任管理)，由 [T66](66-acme-renewal.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.07 真实公网验证](../spec.md#6-https-与信任管理)，由 [T101](101-public-acme.md) 负责整项验收。
- **协作取证** [08.03 四种 HTTPS 结果](../spec.md#8-原子生效与回滚)，由 [T67](67-https-rollback.md) 负责整项验收。
- **协作取证** [09.02 乱序观测](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 12 批。可并行的同批票有 [T34](34-offline-reconciliation.md)、[T39](39-rollback-outcomes.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T46](46-custom-paths.md)、[T49](49-backend-tls.md)、[T71](71-redirect-responses.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
