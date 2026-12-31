# 81: 流量切换、旧机停服与续期停止

**Status:** ready-for-agent

**Blocked by:** [T80 候选机检查与普通、强制换机](80-instance-replacement.md)

**What to build:** 管理台和 API 分别跟踪新机收敛、新请求流量、旧机停服与旧机续期，允许仅确认部分入口。

## 验收判据

- [ ] 按原环境、实例及代次登记来源、时间、位置和范围。逐域名入口对照 DNS 或负载均衡去向与新机请求证据，共用证书指纹不能区分实例。
- [ ] 保持旧 WebSocket 存量连接，验证新流量已切换仍不能判旧机停服。仅隔离网络标已隔离，超时或拒绝 Agent 不作证明。
- [ ] 核实进程停止、存量结束且重启不恢复，或取得可信销毁记录。自动续期另查服务、自启动、验证流量及向 CA 的连接，防止已有授权继续使用。
- [ ] 区分直接观测、运维报告、签发机构结果和管理员确认。失联只保留最后值与时间，缺少证据的范围保持未知。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [10.02 流量、停服和材料](../spec.md#10-换机与旧机处置)，由 [T83](83-decommissioning-closure.md) 负责整项验收。
- **协作取证** [10.03 结案与重开](../spec.md#10-换机与旧机处置)，由 [T83](83-decommissioning-closure.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 17 批。可并行的同批票有 [T82](82-former-instance-materials.md)、[T85](85-redirect-privacy.md)、[T88](88-emergency-access-restriction.md)、[T99](99-caddy-compatibility.md)、[T100](100-shared-ca-rollback.md)、[T103](103-recovery-failures.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T83](83-decommissioning-closure.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
