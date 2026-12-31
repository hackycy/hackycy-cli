# 89: 审计保留期调整与受保护证据清理

**Status:** ready-for-agent

**Blocked by:** [T83 旧机风险结案与重新打开](83-decommissioning-closure.md)、[T88 紧急阻断与重启后的授权核实](88-emergency-access-restriction.md)

**What to build:** 总控可统一维护审计留期，在清理前看清影响并保留仍然解释当前配置或未结事件的证据。

## 验收判据

- [ ] 全局和环境记录默认自各自首次在主控登记起 180 天，迟到、补录、删除及后续事件分别起算，备份恢复不重置。
- [ ] 缩短前预览新旧期限、影响对象、预计数量与受保护记录，二次确认后留痕。无法拆分的依赖不能单独清理。
- [ ] 解释当前有效配置的证据持续保留。未决写入、未结旧机及安全调查延至结案后至少完整一周期，重新核实继续保留。
- [ ] 跨时间边界及多重保护逐项验证，全部条件解除才清理并记录范围、数量、时间。已注销环境按原身份查阅，不能据此复权。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [11.04 紧急阻断与保留期](../spec.md#11-审计与灾难恢复)　同时使撤权状态和独立应急记录不可写，执行紧急阻断并重启。无法排除遗漏时冻结相应访问，范围未知时冻结全部管理访问，核实前不能恢复。推进时钟跨过默认 180 天保留期。按各记录首次登记时间核对补录与清理，解释在用配置的证据继续保留，未决写入、旧机处置和安全调查保留至结案后至少一个完整周期，重新核实时继续保留。已删除环境仅总控管理员可查原审计。
  - 协作票　[T83](83-decommissioning-closure.md)、[T84](84-environment-deletion.md)、[T86](86-audit-visibility.md)、[T88](88-emergency-access-restriction.md)
- **协作取证** [11.06 落后备份](../spec.md#11-审计与灾难恢复)，由 [T104](104-disaster-drill.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 19 批。可并行的同批票有 [T95](95-restore-agent-trust.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T104](104-disaster-drill.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
