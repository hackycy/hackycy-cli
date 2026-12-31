# 94: 恢复现任总控账号与逐项重新授权

**Status:** ready-for-agent

**Blocked by:** [T93 显式备份导入与主控恢复代次切换](93-restore-generation.md)

**What to build:** 运维在受限恢复中核实现任总控账号，随后由该管理员逐项恢复用户和环境角色，旧用户名本身不能用于复权。

## 验收判据

- [ ] 仅允许本机显式重置一个已存在且仍有权的总控账号，核实失败保持受限，保留依据、时间和操作人。
- [ ] 该管理员逐项复核其他账号、总控身份和各环境角色，核实前不恢复原访问，旧会话与密码仍无效。
- [ ] 重发临时密码只交付一次并要求强制改密，检查已撤权者和同名重建账号不能因旧备份获得权限。
- [ ] 中断后沿用已核进度，管理台和全局恢复查询显示剩余限制及责任人，尚未核实的环境仍冻结。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [07.05 事务与幂等](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [11.06 落后备份](../spec.md#11-审计与灾难恢复)，由 [T104](104-disaster-drill.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 9 批。可并行的同批票有 [T18](18-agent-renewal-revocation.md)、[T22](22-agent-polling.md)、[T30](30-recovery-materials.md)、[T70](70-redirect-cycle-preview.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T95](95-restore-agent-trust.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.7 用户 API](../spec.md#47-用户-api) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
