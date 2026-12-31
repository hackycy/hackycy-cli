# 26: Host 完整替换、启停和删除

**Status:** ready-for-agent

**Blocked by:** [T25 保存首个 Host 与原请求查询](25-offline-host-commit.md)

**What to build:** 用户可筛选、读取、完整替换、停用和删除 Host，核对域名是否继续占用及受影响的访问去向。

## 验收判据

- [ ] 列表按类型、域名和启停筛选，详情返回环境版本条件，稳定 ID 不依赖名称或下标。可见范围以当前授权为准。
- [ ] PUT 完整替换保留对象身份，停用保留域名和引用。DELETE 明确释放域名，列出级联移除与独立保留资源。
- [ ] 同环境重复含停用项均定位原始字段与占用者，跨环境同名可保存。不适用字段或编辑冲突无部分结果。
- [ ] 预览展示前后影响、返回保留输入。等价替换不建版，删除后重送原请求只查原结果，不重复删除。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.01 规范化与查重](../spec.md#5-host-与请求转发)，由 [T44](44-domain-reservations.md) 负责整项验收。
- **协作取证** [05.02 输入边界](../spec.md#5-host-与请求转发)，由 [T69](69-redirect-input.md) 负责整项验收。
- **协作取证** [05.04 隔离查环](../spec.md#5-host-与请求转发)，由 [T70](70-redirect-cycle-preview.md) 负责整项验收。
- **协作取证** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [07.04 等价重送](../spec.md#7-配置变更与并发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [07.07 混合增删与引用](../spec.md#7-配置变更与并发)，由 [T55](55-batch-service-references.md) 负责整项验收。
- **协作取证** [09.01 跳过未下发版本](../spec.md#9-断线与独立重启)，由 [T34](34-offline-reconciliation.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 7 批。可并行的同批票有 [T16](16-agent-enrollment.md)、[T27](27-authorized-takeover.md)、[T76](76-host-history.md)、[T90](90-consistent-backup.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T34](34-offline-reconciliation.md)、[T44](44-domain-reservations.md)、[T53](53-host-batch.md)、[T69](69-redirect-input.md)、[T79](79-unbind-rebind.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
