# 30: 原子提交实例恢复材料

**Status:** ready-for-agent

**Blocked by:** [T29 实际切换后的连续运行验证](29-runtime-verification.md)

**What to build:** 变更通过运行验证后，本机原子保存同实例可独立重启的整套依据，并能说明上一份不同内容是否存在。

## 验收判据

- [ ] 切换前备齐分版本依赖并核验归属和权限，保留旧套。清单关联环境、实例、代次、版本、构建、JSON、摘要、验证及提交记录。
- [ ] 只在完整观察通过且无已确认故障时排他提交，原子替换 current.json，再核对实际文件、材料与提交结果。
- [ ] 确认可独立重启后才更新重启恢复版本与最后可用版本。运行基线和真实重启结果单列，不要求重启生产实例。
- [ ] 保留当前及上一套不同内容且完整提交的材料，无上一套明确展示。私钥独立，自动证书存储留在 Caddy，等效版不挤掉备用。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [07.13 版本等效与收敛](../spec.md#7-配置变更与并发)，由 [T77](77-revision-equivalence.md) 负责整项验收。
- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [09.05 断电和应急](../spec.md#9-断线与独立重启)，由 [T37](37-offline-emergency-recovery.md) 负责整项验收。
- **协作取证** [09.06 补写与更新](../spec.md#9-断线与独立重启)，由 [T35](35-startup-repair-retry.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 9 批。可并行的同批票有 [T18](18-agent-renewal-revocation.md)、[T22](22-agent-polling.md)、[T70](70-redirect-cycle-preview.md)、[T94](94-restore-authorization.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T31](31-independent-startup.md)、[T33](33-remote-takeover.md)、[T38](38-automatic-rollback.md)、[T44](44-domain-reservations.md)

## 规格与决策来源

- 规格　[4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
