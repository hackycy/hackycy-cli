# 45: 单地址 HTTP 反向代理与 WebSocket

**Status:** ready-for-agent

**Blocked by:** [T04 业务转发与管理端点隔离验证](04-management-endpoint-isolation.md)、[T44 国际化域名、通配符与真实入口归属](44-domain-reservations.md)

**What to build:** 编辑者在单页直接填写一个默认地址，即可把同一 Host 的普通 HTTP 和 WebSocket 请求转给真实服务。

## 验收判据

- [ ] 明确默认 HTTP，支持内嵌主机名或 IP 加端口，同地址互不关联。禁止业务 Unix Socket、动态地址和任意协议。
- [ ] 对已知管理端点核对实际解析地址，隔离无法满足时拒绝。验证正常回环、内网服务可用。
- [ ] 在独立后端比对方法、正文、原始路径、查询和普通头，同一入口完成 WebSocket 升级，无独立开关。
- [ ] 预览提示本环境重载可能断开长连接，无须额外确认。旧连接断开后用新连接复验升级，转发失败不自动重发已发请求。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [05.08 路径优先级](../spec.md#5-host-与请求转发)，由 [T46](46-custom-paths.md) 负责整项验收。
- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [05.18 受限扩展与隔离](../spec.md#5-host-与请求转发)，由 [T59](59-build-migration.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 12](../spec.md#配置提交与访问)　作为配置编辑者，我希望在同一页填完域名、HTTPS 和默认转发目标，以便一次建好一个 Host。
- [故事 17](../spec.md#配置提交与访问)　作为访客，我希望同一反向代理支持普通请求和 WebSocket，以便客户端在重载后能重新连接。

## 开发顺序

- 功能开发，建议第 11 批。可并行的同批票有 [T33](33-remote-takeover.md)、[T36](36-startup-file-anomaly.md)、[T40](40-manual-retry-rollback.md)、[T61](61-existing-certificate.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T46](46-custom-paths.md)、[T49](49-backend-tls.md)、[T72](72-wildcard-handoff.md)、[T102](102-agent-resilience.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.10 反向代理](../spec.md#410-反向代理) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
