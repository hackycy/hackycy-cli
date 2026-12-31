# 88: 紧急阻断与重启后的授权核实

**Status:** ready-for-agent

**Blocked by:** [T87 审计中断时的保存、下发与恢复](87-audit-interruption.md)

**What to build:** 审计故障时有权者仍可紧急限制管理访问，用户能区分当前已阻断和撤权已永久保存。

## 验收判据

- [ ] 只允许按现有权限退出、终止会话、禁用账号、撤权、吊销 Agent、关闭管理连接或暂停写入，禁止借阻断增加授权。
- [ ] 优先写独立本机记录，标明范围、依据及撤权是否已保存。撤权状态和独立记录均不可写时仍拒绝相关访问，只报告当前阻断。
- [ ] 重启不能以未找到记录推断无撤权。不能排除遗漏时冻结对应范围，范围不明冻结全部管理访问，等待本机运维核实。
- [ ] 恢复后落实撤权并关联原请求和本机证据，缺失部分保留未知，不能恢复旧许可或已失效确认。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [11.04 紧急阻断与保留期](../spec.md#11-审计与灾难恢复)，由 [T89](89-audit-retention.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 40](../spec.md#故障恢复与追溯)　作为总控管理员，我希望审计中断时能紧急阻断管理访问，以便在恢复记录后复核撤权是否持久生效。

## 开发顺序

- 功能开发，建议第 17 批。可并行的同批票有 [T81](81-traffic-cutover.md)、[T82](82-former-instance-materials.md)、[T85](85-redirect-privacy.md)、[T99](99-caddy-compatibility.md)、[T100](100-shared-ca-rollback.md)、[T103](103-recovery-failures.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T89](89-audit-retention.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
