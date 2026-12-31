# 65: 自动 HTTPS 离线筛选与首次签发

**Status:** ready-for-agent

**Blocked by:** [T62 本机选证与入口验证分列](62-endpoint-verification.md)

**What to build:** 编辑者可离线声明自动 HTTPS，符合条件的精确域名由实例自行向 CA 请求证书，主控只保存意图和观测。

## 验收判据

- [ ] 固定并记录公网顶级域、公共后缀和特殊用途清单版本，逐名校验。拒绝保留名及其子域、内网后缀、通配符、公共后缀本身及不合格混合声明。
- [ ] 要求声明公网意图，DNS 尚未可达可保存，提示外部解析、80 或 443 挑战、CA 出站及独立持久化存储要求。
- [ ] 在隔离签发环境完成首次申请，多域名分别核实。私钥和 ACME 账户只留当前实例，不提供集中签发或 DNS 凭据入口。
- [ ] 新增域名等待签发时不借证、不开放明文、不反复重载。核实自动管理和实际状态后独立判定运行验证及最后可用资格。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [06.01 离线筛选与覆盖](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.02 签发等待与查环](../spec.md#6-https-与信任管理)，由 [T72](72-wildcard-handoff.md) 负责整项验收。
- **协作取证** [06.03 部分就绪和到期](../spec.md#6-https-与信任管理)，由 [T66](66-acme-renewal.md) 负责整项验收。
- **协作取证** [06.04 续期失败](../spec.md#6-https-与信任管理)，由 [T66](66-acme-renewal.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.07 真实公网验证](../spec.md#6-https-与信任管理)，由 [T101](101-public-acme.md) 负责整项验收。
- **协作取证** [07.13 版本等效与收敛](../spec.md#7-配置变更与并发)，由 [T77](77-revision-equivalence.md) 负责整项验收。
- **协作取证** [08.03 四种 HTTPS 结果](../spec.md#8-原子生效与回滚)，由 [T67](67-https-rollback.md) 负责整项验收。
- **协作取证** [10.01 先撤旧再启新](../spec.md#10-换机与旧机处置)，由 [T80](80-instance-replacement.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 23](../spec.md#配置提交与访问)　作为配置编辑者，我希望选用现有材料或声明自动 HTTPS，以便无须接触私钥也能配置访问。

## 开发顺序

- 功能开发，建议第 13 批。可并行的同批票有 [T35](35-startup-repair-retry.md)、[T43](43-authorization-at-dispatch.md)、[T47](47-request-conditions.md)、[T51](51-backend-health.md)、[T54](54-shared-backends.md)、[T63](63-certificate-replacement.md)、[T79](79-unbind-rebind.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)、[T80](80-instance-replacement.md)

## 规格与决策来源

- 规格　[4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
