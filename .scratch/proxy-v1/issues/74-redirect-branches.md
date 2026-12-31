# 74: 多跳方法分支、未知请求头与停止条件

**Status:** ready-for-agent

**Blocked by:** [T48 路径改写、查询与请求头处理](48-forwarding-rewrite.md)、[T71 两种跳转模式与真实逐跳响应](71-redirect-responses.md)

**What to build:** 用户在单页试算不同客户端的逐跳去向，知道哪些响应来自配置、哪些取决于客户端以及哪些下游条件仍然未知。

## 验收判据

- [ ] 总控进入 Hosts 复核三种类型、默认目标、路径、HTTPS、启停和删除。返回修改保留输入，按权限显示真实环境名，404 和跳转不访问后端。
- [ ] 从 POST 先同名 308 再业务跳转，301/302 分列改 GET 与保留 POST，307/308 保留当前方法，已变 GET 的分支后续不变，不能保证正文或头已重发。
- [ ] 首跳普通头不自动沿用。下游依赖未知时允许补填具体值或明确未携带，分列命中路径、改写、目标和停止原因。
- [ ] 不跟随止于上一响应，TLS 实际失败时无该跳 HTTP 状态或命中。试算零请求，用独立客户端与后端标识复核各分支，样例不影响风险确认。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)　从总控进入甲，核对菜单、环境名、刷新与深链。在 Hosts 单页填域名与转发地址，预览、返回修改、再保存。输入保留且只提交甲。脚本通过相同的环境内 `/hosts` 整体提交三种 Host。核对 HTTPS、启停、删除、路径例外及字段报错。返回 404 和重定向均无需后端，用请求计数证明未转发。
  - 协作票　[T12](12-environment-workspace.md)、[T24](24-not-found-preview.md)、[T25](25-offline-host-commit.md)、[T26](26-host-lifecycle.md)、[T45](45-http-websocket.md)、[T46](46-custom-paths.md)、[T61](61-existing-certificate.md)、[T71](71-redirect-responses.md)
- [ ] **最终验收** [05.15 跳转后按方法分流](../spec.md#5-host-与请求转发)　从管理台和 API 分别试算 `POST http://old.example.com/orders?x=2&x=1#detail`，核实未发出业务请求。独立客户端关闭自动跟随，逐跳对比同名 308、HTTPS 业务响应及精确的 `Location`。业务为 301、302 时分别模拟改用 GET 和保留 POST 的客户端，用测试后端的方法与命中标识核对订单查询、订单提交。业务为 307、308 时只有 POST 分支。另在 302 之后串接 307，已改为 GET 的分支仍为 GET。跨入口 301、302 的正文提醒不增加必确认项，试算 GET 也不能免除原有确认。
  - 协作票　[T47](47-request-conditions.md)、[T48](48-forwarding-rewrite.md)、[T71](71-redirect-responses.md)
- [ ] **最终验收** [05.16 未知条件与停止](../spec.md#5-host-与请求转发)　让 GET 还依赖 `X-Version`。仅首跳填写时后续去向待定，再对目标跳分别补填 `v2` 和明确未携带，对照实际匹配。客户端不跟随时止于上一响应，下一跳 TLS 失败时无该跳 HTTP 状态码或后端命中证据。证书待核实仍须按握手成功继续查环。
  - 协作票　[T47](47-request-conditions.md)、[T61](61-existing-certificate.md)、[T70](70-redirect-cycle-preview.md)、[T71](71-redirect-responses.md)
- **协作取证** [05.17 客户端片段](../spec.md#5-host-与请求转发)，由 [T75](75-redirect-fragments.md) 负责整项验收。
- **协作取证** [07.01 完整网址与摘要](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.02 比较真实变化](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.03 拒绝与定位](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

## 对应用户故事

- [故事 20](../spec.md#配置提交与访问)　作为配置编辑者，我希望用临时样例逐跳核对不同方法和请求头的匹配结果，以便不访问实际业务也能发现配置问题。

## 开发顺序

- 功能开发，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T75](75-redirect-fragments.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.10 反向代理](../spec.md#410-反向代理) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [管理台交互原型](../../proxy-control-plane/prototype/console.html)仅参考 A 单页表单，演示数据不作产品验收依据。
