# 35: 启动材料补写与正常断电恢复

**Status:** ready-for-agent

**Blocked by:** [T31 无管理进程的独立启动检查](31-independent-startup.md)、[T34 离线连续保存与追赶最新期望](34-offline-reconciliation.md)

**What to build:** 当运行验证已通过而启动材料尚未更新时，业务保留 V11，用户仍能保存 V12 并看清重启风险。

## 验收判据

- [ ] 令 V11 运行通过但更新失败且 V10 仍完整，告警运行已生效、重启恢复未更新，重启恢复版本与最后可用仍为 V10。
- [ ] 重核当前授权、实例、验证结果、运行、材料与旧文件，仅补写 V11。完成前不得自动切换 V12，不重复加载或缩短验证。
- [ ] 旧文件被外改则停止补写转入异常处理。长期不可写时提示管理员可主动恢复已核实的 V10。
- [ ] 另测停管理后正常从 V10 重启，排除旧写入并核实现场后允许追赶 V12，原操作记中断、已知失败或未知，不虚报回滚。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [09.06 补写与更新](../spec.md#9-断线与独立重启)　V11 通过验证但写启动材料失败时保存 V12。保持 V11 转发，核实后只补写 V11，完成前不自动切换 V12。另测正常从 V10 重启，已排除旧写入且无其他暂停即可追赶 V12，历史未知不虚报回滚。
  - 协作票　[T30](30-recovery-materials.md)、[T31](31-independent-startup.md)、[T34](34-offline-reconciliation.md)
- **协作取证** [09.04 连续观察与退避](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.05 断电和应急](../spec.md#9-断线与独立重启)，由 [T37](37-offline-emergency-recovery.md) 负责整项验收。
- **协作取证** [11.02 审计中断](../spec.md#11-审计与灾难恢复)，由 [T87](87-audit-interruption.md) 负责整项验收。
- **协作取证** [11.05 密钥和材料依赖](../spec.md#11-审计与灾难恢复)，由 [T92](92-material-retention.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 13 批。可并行的同批票有 [T43](43-authorization-at-dispatch.md)、[T47](47-request-conditions.md)、[T51](51-backend-health.md)、[T54](54-shared-backends.md)、[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)、[T79](79-unbind-rebind.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T37](37-offline-emergency-recovery.md)、[T87](87-audit-interruption.md)、[T92](92-material-retention.md)

## 规格与决策来源

- 规格　[4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
