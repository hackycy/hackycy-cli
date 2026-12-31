# 61: 选用已有证书与强制 HTTPS

**Status:** ready-for-agent

**Blocked by:** [T44 国际化域名、通配符与真实入口归属](44-domain-reservations.md)、[T60 临时证书材料加密上传与到期清理](60-staged-certificate-material.md)

**What to build:** 用户可为多个域名的 Host 选择同环境已有证书，确认覆盖后据此真实提供 HTTPS，并决定是否保留 HTTP 业务。

## 验收判据

- [ ] 管理员确认临时材料后形成正式版本，编辑者只能选择。按规范 ASCII SAN 逐名核验，根域与通配声明各需覆盖，多精确 SAN 不能代替通配。
- [ ] 精确名可显式选择覆盖它的通配证书。任一域名缺失、构建不能可靠选证或端口不匹配的组合均拒绝，错误定位相关声明。
- [ ] HTTPS 默认强制，HTTP 80 的 308 使用具体规范名、HTTPS 443 及原路径查询，不带原端口或星号。关闭强制后双协议可用，HSTS 默认关闭。
- [ ] 核对仅 HTTP 与停用精确项无回落，端口矛盾不转发或跳转。真实新握手选中指定版本，Host 不存私钥，停用保留引用，删除或改仅 HTTP 解除引用。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.03 服务端口](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.05 通配符接手](../spec.md#5-host-与请求转发)，由 [T72](72-wildcard-handoff.md) 负责整项验收。
- **协作取证** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [05.12 逐跳响应](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.13 两种网址模式](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.16 未知条件与停止](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [06.01 离线筛选与覆盖](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 11 批。可并行的同批票有 [T33](33-remote-takeover.md)、[T36](36-startup-file-anomaly.md)、[T40](40-manual-retry-rollback.md)、[T45](45-http-websocket.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T62](62-endpoint-verification.md)、[T71](71-redirect-responses.md)

## 规格与决策来源

- 规格　[4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
