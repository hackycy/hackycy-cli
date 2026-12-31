# 75: 片段继承、清空和真实客户端验证

**Status:** ready-for-agent

**Blocked by:** [T74 多跳方法分支、未知请求头与停止条件](74-redirect-branches.md)

**What to build:** 用户可以区分服务器响应中的 Location 和浏览器解析后的地址，了解片段如何继承、清空或替换。

## 验收判据

- [ ] 从带片段的样例依次设置无片段、显式空片段和新片段目标，保存回读、差异与真实 Location 保持区分。
- [ ] 浏览器分别继承、清空、替换，三次后端请求目标相同，片段不进入 HTTP、匹配或查环。跨入口继承只提醒。
- [ ] 保留模式和同名升级不拼来访片段。独立客户端携无效占位查询验证保留模式原样传递，固定模式不合并，管理输入检查不改业务流量。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.17 客户端片段](../spec.md#5-host-与请求转发)　从带 `#detail` 的网址出发，固定目标分别以 `/orders`、`/orders#`、`/orders#intro` 结束。核对回读与响应头原样区别，浏览器分别继承、清空、替换片段。三次后端请求目标均为 `/orders`。跨入口继承只提醒。再用无敏感信息的占位参数 `?token=demo` 发独立业务请求，确认保留模式原样传递，固定模式不合并，管理输入的拒绝规则不改变真实转发。
  - 协作票　[T69](69-redirect-input.md)、[T71](71-redirect-responses.md)、[T74](74-redirect-branches.md)
- **协作取证** [07.01 完整网址与摘要](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.02 比较真实变化](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 16 批。可并行的同批票有 [T52](52-forwarding-attribution.md)、[T59](59-build-migration.md)、[T80](80-instance-replacement.md)、[T87](87-audit-interruption.md)、[T92](92-material-retention.md)、[T98](98-batch-parity.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T85](85-redirect-privacy.md)

## 规格与决策来源

- 规格　[4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
