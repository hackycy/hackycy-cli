# 46: 自定义路径与无默认目标的反代

**Status:** ready-for-agent

**Blocked by:** [T45 单地址 HTTP 反向代理与 WebSocket](45-http-websocket.md)

**What to build:** 反向代理可以在同一 Host 内按自定义路径选择不同去向，也可取消默认目标只开放指定路径。

## 验收判据

- [ ] 路径属于 Host，创建默认启用，分配 pathId，完整替换或移动保留身份，移除列入删除影响，不能单独写路径。
- [ ] 依次按精确、最长非根段前缀、用户排序正则、默认目标处理。精确及前缀忽略大小写，正则默认忽略且可显式区分。
- [ ] 用 /api、/API/users/42?id=1、/apix 和重叠正则对照预览及后端标识，精确域名停用仍不落通配。
- [ ] 停用路径保留配置和引用但退出匹配。无默认且未命中直接 404，不联系后端，选中后失败不改道。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.08 路径优先级](../spec.md#5-host-与请求转发)　同时配置精确域名与单层通配符。停用精确 Host 仍占用域名，删除才释放。为精确 Host 配置精确路径 `/api`、前缀 `/api/users`、前缀 `/api`、正则与默认转发。用 `/api`、`/API/users/42?id=1`、`/apix` 分别验证精确、最长前缀、默认去向。取消默认后未匹配返回 404。停用路径重新匹配，选中后失败不改道。
  - 协作票　[T44](44-domain-reservations.md)、[T45](45-http-websocket.md)
- **协作取证** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [05.10 显式复用](../spec.md#5-host-与请求转发)，由 [T55](55-batch-service-references.md) 负责整项验收。

## 对应用户故事

- [故事 14](../spec.md#配置提交与访问)　作为配置编辑者，我希望只开放指定路径，以便其余请求直接返回 404。

## 开发顺序

- 功能开发，建议第 12 批。可并行的同批票有 [T34](34-offline-reconciliation.md)、[T39](39-rollback-outcomes.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T49](49-backend-tls.md)、[T62](62-endpoint-verification.md)、[T71](71-redirect-responses.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T47](47-request-conditions.md)、[T54](54-shared-backends.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.10 反向代理](../spec.md#410-反向代理) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
