# 86: 全局审计、环境审计与角色可见范围

**Status:** ready-for-agent

**Blocked by:** [T54 显式共享、修改与改回独立地址](54-shared-backends.md)、[T76 从 Host 追溯版本、操作与历史证据](76-host-history.md)、[T84 删除已解绑环境与同名重建](84-environment-deletion.md)

**What to build:** 各角色从同一变更查询与身份相符的历史，并能区分全局事项、环境事项及全局行为对单个环境的影响。

## 验收判据

- [ ] 只读者和编辑者能查获权业务结果，不能读取登录 IP、会话细节、授权历史及其他拒绝。环境管理员限本环境完整脱敏审计，总控另查全局和已删除环境。
- [ ] 未登录、登录失败及不可见环境拒绝归全局，可见但无权归该环境。甲引用乙对外 404，甲仅通用拒绝，全局按实留证，乙无甲详情。
- [ ] 全局授权撤销分别关联各环境的局部影响，失效 Agent 按可核实身份关联原绑定和安全记录，全程保留原用户与环境 ID。
- [ ] 分页筛选及沿关联查看重新核权，完整审计查阅逐次记录。正常浏览、正常心跳和预览不逐次记审计，脱敏记录不提供单条删除。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [11.03 四种身份](../spec.md#11-审计与灾难恢复)　用只读者、配置编辑者、环境管理员、总控管理员分别查同一变更。前两者只查授权范围内的脱敏业务结果，环境管理员可查本环境完整脱敏审计，总控管理员另可查全局和已删除环境审计。请求不可见环境的拒绝记全局，能看甲但无权改记甲。在甲引用乙的资源，对外返回 `404`，甲只记通用拒绝原因，全局留可核实的归属，乙不得披露甲的信息。
  - 协作票　[T11](11-user-administration.md)、[T13](13-environment-roles.md)、[T54](54-shared-backends.md)、[T76](76-host-history.md)、[T84](84-environment-deletion.md)
- **协作取证** [11.02 审计中断](../spec.md#11-审计与灾难恢复)，由 [T87](87-audit-interruption.md) 负责整项验收。
- **协作取证** [11.04 紧急阻断与保留期](../spec.md#11-审计与灾难恢复)，由 [T89](89-audit-retention.md) 负责整项验收。

## 对应用户故事

- [故事 37](../spec.md#故障恢复与追溯)　作为总控管理员，我希望删除环境后仍能追查原绑定，以便同名重建不继承旧授权和历史。

## 开发顺序

- 功能开发，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T87](87-audit-interruption.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.7 用户 API](../spec.md#47-用户-api) · [4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
