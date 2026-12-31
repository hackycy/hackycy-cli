# 25: 保存首个 Host 与原请求查询

**Status:** ready-for-agent

**Blocked by:** [T24 未绑定环境预览首个 404 Host](24-not-found-preview.md)

**What to build:** 在未绑定或离线环境保存首个 Host，用户能分别核对主控保存、待执行操作及当前现场，丢失响应后找回原结果。

## 验收判据

- [ ] 管理台预览后按真实环境名提交，脚本可直接提交无必确认的普通变更。If-Match 使用不透明期望条件，独立于 Caddy ETag。
- [ ] 先按当前身份、范围、恢复代次与引用核权，再按 Idempotency-Key 查原语义，最后检查新提交条件。并发同键只成功一次，改义 409，缺条件 428，过旧 412。
- [ ] 纯 Go SQLite 同一事务提交对象、完整快照、构建、生成结果、请求去重、操作、待办及审计。不等待外部实例，提交前后分别中断核实全有或全无。
- [ ] 成功 201 返回关联 ID 和 deduplicateUntil，正常至少 24 小时。原样重送返回原版本与操作，当前期望可更新，过期不自动新建。说明恢复代次和过期键识别契约。
- [ ] 通过操作与状态查询区分保存、执行、现场。无变化 200 不重载，事务未知先核实，错误含稳定原因、定位和下一步。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [01.03 接管资格](../spec.md#1-首次启动与实例接管)，由 [T27](27-authorized-takeover.md) 负责整项验收。
- **协作取证** [02.03 撤权时点](../spec.md#2-用户与权限)，由 [T43](43-authorization-at-dispatch.md) 负责整项验收。
- **协作取证** [05.01 规范化与查重](../spec.md#5-host-与请求转发)，由 [T44](44-domain-reservations.md) 负责整项验收。
- **协作取证** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [07.02 比较真实变化](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.04 等价重送](../spec.md#7-配置变更与并发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [07.05 事务与幂等](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [07.09 响应丢失后换序重送](../spec.md#7-配置变更与并发)，由 [T56](56-batch-replay.md) 负责整项验收。
- **协作取证** [07.11 期限与一次性交付](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [09.01 跳过未下发版本](../spec.md#9-断线与独立重启)，由 [T34](34-offline-reconciliation.md) 负责整项验收。
- **协作取证** [11.02 审计中断](../spec.md#11-审计与灾难恢复)，由 [T87](87-audit-interruption.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 26](../spec.md#配置提交与访问)　作为脚本调用者，我希望通过短期会话独立完成预览、提交和查询，以便没有浏览器或通知流时也能管理环境。

## 开发顺序

- 功能开发，建议第 6 批。可并行的同批票有 [T14](14-authorization-events.md)、[T15](15-enrollment-credentials.md)、[T21](21-local-observations.md)、[T60](60-staged-certificate-material.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T26](26-host-lifecycle.md)、[T27](27-authorized-takeover.md)、[T76](76-host-history.md)、[T90](90-consistent-backup.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
