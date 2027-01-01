# 03: 精确域名、通配符与 SNI 选证验证

**Status:** done

**Blocked by:** None (can start immediately)

**What to build:** 验证每个候选构建对重叠域名、端口、HTTPS 与停用规则的表达能力，输出能按具体组合判定的兼容记录。

## 验证结果

[独立实例复现步骤与逐项判定](../evidence/03-caddy-certificate-selection.md) · [完整实测记录](../evidence/03-caddy-certificate-selection.txt) · [验收测试](../../../acceptance/caddy_certificate_selection_test.go)

官方 v2.11.9 macOS arm64 在默认选证和同算法筛选下均会向待签发精确名出示已有通配证书。仅有一张 ECDSA 通配证书与一个自动 RSA 精确名时，按精确 SNI 筛选 RSA 通过本次验证。停用后实测继续验证与续期，业务未到后端。协议与端口冲突用回环高端口验证。构建仍为候选，未通过或未验证的组合不得开放。

## 验收判据

- [x] 使用可控域名和隔离签发环境，在已有通配证书覆盖的范围内建立自动精确名。待签发时不借证、不降级，签发后新握手选自己的证书。
- [x] 用未被精确项占用的代表名复核通配符，精确项仅 HTTP、停用或证书未就绪时均无错误回落。
- [x] 停用自动 Host 后观察验证与续期仍能继续且无新业务，关闭强制跳转后分别实测 HTTP 与 HTTPS。
- [x] 让请求实际到达的协议或端口与声明不符，检查响应、Location 和后端计数。逐项记录本机 SNI、入口信任和业务结果。
- [x] 交付可复现步骤、环境和版本、期望与实际结果、失败或未验证的范围及证据。验证票可记录不支持的结论，相关能力仍须取得通过证据才能开放。

## 规格验收与协作

- **协作取证** [05.03 服务端口](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [06.02 签发等待与查环](../spec.md#6-https-与信任管理)，由 [T72](72-wildcard-handoff.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 技术验证，建议第 1 批。可并行的同批票有 [T01](01-caddy-conditional-write.md)、[T02](02-caddy-recovery-restart.md)、[T04](04-management-endpoint-isolation.md)、[T05](05-forwarding-error-evidence.md)、[T06](06-storage-durability.md)、[T07](07-proxy-server-command.md)。可立即开始。
- 直接后续票　[T44](44-domain-reservations.md)

## 规格与决策来源

- 规格　[4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
- [转发与自动 HTTPS 调研](../../proxy-control-plane/research/site-tls.md)。调研仅说明证据范围，兼容性由独立实例实测判定。
