# 72: 精确例外、通配符接手与待签发查环

**Status:** ready-for-agent

**Blocked by:** [T45 单地址 HTTP 反向代理与 WebSocket](45-http-websocket.md)、[T65 自动 HTTPS 离线筛选与首次签发](65-automatic-https.md)、[T71 两种跳转模式与真实逐跳响应](71-redirect-responses.md)

**What to build:** 用户能预见删除精确 Host 后由谁接收流量，以及待签发可能产生的跳转环和新增风险。

## 验收判据

- [ ] 精确项停用、仅 HTTP 或尚未签发时不能落入通配符，分别展示停止原因或若握手成功后的链路。签发后新握手核实自己的证书与实际转发。
- [ ] 检查同环境精确例外和未直接修改的 Host。删除使通配符跳回自身或待签发入口形成互跳时返回 422，不能以握手未完成豁免。
- [ ] 删除使跨入口保留模式 307 获得新来源时，两种风险各自确认。只在同规则、目标和风险相同且列全来源时合并。
- [ ] 仅缩小来源或等价更改不重复确认。构建不能可靠隔离的组合保存前拒绝，不试写实例。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.05 通配符接手](../spec.md#5-host-与请求转发)　保持 `*.example.com` 跳往 `https://app.example.com/`，分别让精确 Host 停用、仅 HTTP、启用 HTTPS 反向代理。前两种允许保存，预览分别显示「已停用」「未提供 HTTPS」，不得落到通配符。第三种由精确 Host 接收。删除精确 Host 导致自循环时返回 `422`。另将通配符改为保留路径与查询的跨入口 307，确认保存后再删除精确 Host。核对新增来源和精确例外，分别缺任一确认均返回 `409`，确认齐全才成功。仅缩小来源范围不重复确认。
  - 协作票　[T44](44-domain-reservations.md)、[T61](61-existing-certificate.md)、[T70](70-redirect-cycle-preview.md)、[T71](71-redirect-responses.md)
- [ ] **最终验收** [06.02 签发等待与查环](../spec.md#6-https-与信任管理)　让符合条件的精确名等待自动签发，另配覆盖它的通配符。预览标明后续以握手成功为条件，新增会造成互跳的规则仍返回 `422` 并给出完整循环链。换成无环目标可保存，分别核实签发前后本机选证、可用性和跳转。构建无法保证精确名隔离或端口匹配时，保存前拒绝相应组合。
  - 协作票　[T03](03-caddy-certificate-selection.md)、[T65](65-automatic-https.md)、[T70](70-redirect-cycle-preview.md)、[T71](71-redirect-responses.md)
- **协作取证** [05.06 同批删除与修正跳转](../spec.md#5-host-与请求转发)，由 [T73](73-batch-redirect-handoff.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T37](37-offline-emergency-recovery.md)、[T48](48-forwarding-rewrite.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T77](77-revision-equivalence.md)、[T84](84-environment-deletion.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T73](73-batch-redirect-handoff.md)、[T99](99-caddy-compatibility.md)

## 规格与决策来源

- 规格　[4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
