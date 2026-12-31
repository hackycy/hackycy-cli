# 49: HTTPS 后端与服务名称验证

**Status:** ready-for-agent

**Blocked by:** [T45 单地址 HTTP 反向代理与 WebSocket](45-http-websocket.md)

**What to build:** 反向代理可以独立选择 HTTPS 后端，按 IP 建连时也能指定预期的 TLS 服务名称。

## 验收判据

- [ ] 同一目标的后端共用协议，与对外 HTTPS 选择独立。HTTPS 默认使用后端服务名称作为 Host，可经专用字段明确覆盖。
- [ ] 验证服务名称、证书链和有效期。IP 连接使用指定 TLS Server Name，分别测正确、错误名称、过期及不受信任链。
- [ ] 连接前提和实际解析地址都满足管理端点隔离，不开放跳过校验的业务选项或原生旁路。
- [ ] 真实握手失败按阶段报告连接错误，不能自动改走明文或其他路径。后端实际返回同码时保留其业务响应。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [05.18 受限扩展与隔离](../spec.md#5-host-与请求转发)，由 [T59](59-build-migration.md) 负责整项验收。
- **协作取证** [08.02 错误归因](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 12 批。可并行的同批票有 [T34](34-offline-reconciliation.md)、[T39](39-rollback-outcomes.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T46](46-custom-paths.md)、[T62](62-endpoint-verification.md)、[T71](71-redirect-responses.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T50](50-node-selection.md)、[T51](51-backend-health.md)、[T64](64-backend-trust-ca.md)

## 规格与决策来源

- 规格　[4.10 反向代理](../spec.md#410-反向代理) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
