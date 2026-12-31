# 70: 本环境查环与风险确认预览

**Status:** ready-for-agent

**Blocked by:** [T69 固定跳转网址与临时样例输入检查](69-redirect-input.md)

**What to build:** 在变更预览中展示本环境完整跳转链与各类风险，提交前即可发现跨 Host 的确定循环。

## 验收判据

- [ ] 按整份最终状态遍历启用入口，含强制升级、精确例外和通配范围内的具体目标。协议、具体规范主机和有效端口再次出现即成环，改变路径、查询或片段无效。
- [ ] 跨环境同名或外部目标标本环境未管理、后续未知，不凭 DNS 或操作者在乙的权限补全。停用不参与查环，重新启用时复查。
- [ ] 环按 422 列动作、字段和逐跳链。无环时跨入口保留路径查询与 307/308 可能重发正文分别确认，同名升级本身豁免。
- [ ] 跨入口 301/302 可能重发正文、继承片段及永久缓存属提醒。按实际来源集合判断新增风险，样例 GET 或不跟随不能减免。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.04 隔离查环](../spec.md#5-host-与请求转发)　在甲配置 `old.example.com` 跳往 `https://only-b.example.net/`，甲无匹配，乙有同名目标且跳回 `https://old.example.com/`。甲的预览在目标处标「本环境未管理，后续未知」，不报告跨环境循环，不披露乙的配置。即使操作者能管理两边，结果也相同。
  - 协作票　[T12](12-environment-workspace.md)、[T26](26-host-lifecycle.md)、[T69](69-redirect-input.md)
- **协作取证** [05.05 通配符接手](../spec.md#5-host-与请求转发)，由 [T72](72-wildcard-handoff.md) 负责整项验收。
- **协作取证** [05.12 逐跳响应](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.13 两种网址模式](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.14 循环与确认](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.16 未知条件与停止](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [06.02 签发等待与查环](../spec.md#6-https-与信任管理)，由 [T72](72-wildcard-handoff.md) 负责整项验收。
- **协作取证** [07.06 最终状态查环](../spec.md#7-配置变更与并发)，由 [T73](73-batch-redirect-handoff.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 9 批。可并行的同批票有 [T18](18-agent-renewal-revocation.md)、[T22](22-agent-polling.md)、[T30](30-recovery-materials.md)、[T94](94-restore-authorization.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T71](71-redirect-responses.md)

## 规格与决策来源

- 规格　[4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
