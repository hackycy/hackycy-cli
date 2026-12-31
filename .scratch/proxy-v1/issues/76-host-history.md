# 76: 从 Host 追溯版本、操作与历史证据

**Status:** ready-for-agent

**Blocked by:** [T13 环境成员及三种环境角色](13-environment-roles.md)、[T25 保存首个 Host 与原请求查询](25-offline-host-commit.md)

**What to build:** 获权用户可从 Host 找到当时的人员、影响、请求与版本，再沿变更操作回查为何当前实际版本落后。

## 验收判据

- [ ] 按时间、人员、Host、版本、操作、结果筛选历史并游标分页，逐次核对环境与角色。展示当时用户名和原 ID、原引用及解除后的历史影响。
- [ ] 关联请求、确认、目标、基线、尝试和适用的执行记录，区分保存无变化、已保存待办、实际加载与无需重载，等待原因和下一步可追查。
- [ ] 分列发生、现场检查和主控登记时间。现场报告可代录，保留实际执行人、来源、范围、外部引用及确认人，时钟存疑和缺口明确标示。
- [ ] 更正只追加并关联原 ID、来源与原因，不覆盖原判断，不提供改写、单条删除或任意附件，普通业务角色仅看获权的脱敏业务结果。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [07.01 完整网址与摘要](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.10 双入口取证](../spec.md#7-配置变更与并发)，由 [T98](98-batch-parity.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [11.02 审计中断](../spec.md#11-审计与灾难恢复)，由 [T87](87-audit-interruption.md) 负责整项验收。
- **协作取证** [11.03 四种身份](../spec.md#11-审计与灾难恢复)，由 [T86](86-audit-visibility.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 38](../spec.md#故障恢复与追溯)　作为只读者，我希望从 Host 找到当时的提交人、影响和执行结果，以便知道当前实际版本为何落后。

## 开发顺序

- 功能开发，建议第 7 批。可并行的同批票有 [T16](16-agent-enrollment.md)、[T26](26-host-lifecycle.md)、[T27](27-authorized-takeover.md)、[T90](90-consistent-backup.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T85](85-redirect-privacy.md)、[T86](86-audit-visibility.md)、[T98](98-batch-parity.md)、[T100](100-shared-ca-rollback.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
