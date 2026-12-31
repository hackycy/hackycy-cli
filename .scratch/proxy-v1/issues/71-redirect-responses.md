# 71: 两种跳转模式与真实逐跳响应

**Status:** ready-for-agent

**Blocked by:** [T61 选用已有证书与强制 HTTPS](61-existing-certificate.md)、[T70 本环境查环与风险确认预览](70-redirect-cycle-preview.md)

**What to build:** 编辑者可在 Host 表单和脚本保存固定或保留模式，并用关闭自动跟随的真实客户端核对每跳响应。

## 验收判据

- [ ] 验证默认 302、301、307、308，固定目标只取自带路径、查询和片段，保留模式原样传递来访大小写、转义、重复查询及次序，不联系后端。
- [ ] 强制 HTTPS 先 308 到同一具体规范域名，保留路径查询。关闭强制后双协议直接按业务响应，启用 HTTPS 的来源始终禁止跳往 HTTP。
- [ ] 端口冲突不转发或跳转。默认端口等价，不受管端口保留并标未知。提交重查环和逐项确认，单项按 Preview-Id 与 Confirmed-Warnings 受理。
- [ ] 同键等价写法返回原结果，新键当前条件且等价时 200 不重载。重复项不得因规范化被放过，确认失效与过期条件分开响应。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.03 服务端口](../spec.md#5-host-与请求转发)　用已有证书开启强制 HTTPS。访问 `http://App.Example.com.:80/docs?id=7`，对照预览和实际 308 的 `Location` 为 `https://app.example.com/docs?id=7`。请求实际到达 80 却声明 `:8443` 时，核实无跳转和后端请求。另设固定目标，依次提交省略端口、`:443`、`:0443` 和 `:08443` 的 HTTPS 地址。前三者回读及响应相同，末项保留 `:8443` 并标后续未知。
  - 协作票　[T03](03-caddy-certificate-selection.md)、[T44](44-domain-reservations.md)、[T61](61-existing-certificate.md)、[T69](69-redirect-input.md)
- [ ] **最终验收** [05.12 逐跳响应](../spec.md#5-host-与请求转发)　关闭自动跟随，用 POST 请求 `/Docs/a%2Fb?x=2&x=1`。核对回读、预览及每一跳的状态码与 `Location`。强制 HTTPS 先同域 308，业务跳转分别测 301、默认 302、307、308。固定网址只用目标，保留模式保留原转义和参数顺序。跨入口携带路径与查询、保留方法两项风险分别确认，缺确认返回 `409`。禁止降级及删除精确 Host 后通配符确定成环返回 `422`，不建版。未管理端口标后续未知。
  - 协作票　[T61](61-existing-certificate.md)、[T69](69-redirect-input.md)、[T70](70-redirect-cycle-preview.md)
- [ ] **最终验收** [05.13 两种网址模式](../spec.md#5-host-与请求转发)　固定目标分别用 `https://app.example.com?from=old` 和 `https://app.example.com/welcome?from=old#intro`，核对首个目标补根路径、第二个目标保留片段，两者都不合并来访查询。保留模式下目标另带非根路径、查询或片段应拒绝。关闭强制 HTTPS 后分别从 HTTP 和 HTTPS 直接收到业务跳转，仍禁止 HTTPS Host 降级。开启时即使业务目标固定，升级那一跳也保留原路径与查询。原域名 TLS 未就绪时不能绕过升级。
  - 协作票　[T61](61-existing-certificate.md)、[T69](69-redirect-input.md)、[T70](70-redirect-cycle-preview.md)
- [ ] **最终验收** [05.14 循环与确认](../spec.md#5-host-与请求转发)　分别构造同一入口仅改路径的自循环、两个 Host 互跳和显式默认端口造成的回环。预览列出逐跳链路，提交返回 `422` 且不建版。停用的跳转不参与成环，重新启用时复查。对跨入口的保留模式和 307 或 308 组合，分别漏确认一项均须拒绝。停用草稿只提示，启用时逐项确认，无关修改不重复要求确认。
  - 协作票　[T69](69-redirect-input.md)、[T70](70-redirect-cycle-preview.md)
- [ ] **最终验收** [07.04 等价重送](../spec.md#7-配置变更与并发)　从一次成功修改开始，仅切换大小写、尾点、Unicode 与 Punycode 写法、域名排列或目标默认端口。原条件同键重送返回原结果。新键携当前版本条件再次修改返回 `200`，审计记为「无变化」，不产生新版本、操作或重载。用新键提交含重复域名的列表须拒绝，不得按无变化放行。
  - 协作票　[T25](25-offline-host-commit.md)、[T26](26-host-lifecycle.md)、[T44](44-domain-reservations.md)、[T69](69-redirect-input.md)
- **协作取证** [05.05 通配符接手](../spec.md#5-host-与请求转发)，由 [T72](72-wildcard-handoff.md) 负责整项验收。
- **协作取证** [05.06 同批删除与修正跳转](../spec.md#5-host-与请求转发)，由 [T73](73-batch-redirect-handoff.md) 负责整项验收。
- **协作取证** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [05.15 跳转后按方法分流](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [05.16 未知条件与停止](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [05.17 客户端片段](../spec.md#5-host-与请求转发)，由 [T75](75-redirect-fragments.md) 负责整项验收。
- **协作取证** [06.02 签发等待与查环](../spec.md#6-https-与信任管理)，由 [T72](72-wildcard-handoff.md) 负责整项验收。
- **协作取证** [07.01 完整网址与摘要](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.02 比较真实变化](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.06 最终状态查环](../spec.md#7-配置变更与并发)，由 [T73](73-batch-redirect-handoff.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

## 对应用户故事

- [故事 19](../spec.md#配置提交与访问)　作为配置编辑者，我希望为重定向选择状态码、固定网址或保留原路径和查询，以便知道客户端可能向哪里重发请求。

## 开发顺序

- 功能开发，建议第 12 批。可并行的同批票有 [T34](34-offline-reconciliation.md)、[T39](39-rollback-outcomes.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T46](46-custom-paths.md)、[T49](49-backend-tls.md)、[T62](62-endpoint-verification.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T72](72-wildcard-handoff.md)、[T74](74-redirect-branches.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
