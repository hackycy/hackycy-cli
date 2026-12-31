# 87: 审计中断时的保存、下发与恢复

**Status:** ready-for-agent

**Blocked by:** [T35 启动材料补写与正常断电恢复](35-startup-repair-retry.md)、[T40 手动重试与主动回滚](40-manual-retry-rollback.md)、[T86 全局审计、环境审计与角色可见范围](86-audit-visibility.md)

**What to build:** 常规审计中断时用户可以看到受影响范围与等待原因，主控阻止缺少持久授权的新写入，恢复后按真实证据续办。

## 验收判据

- [ ] 在业务提交、授权新增、临时凭据、人工确认、重试和主动回滚处使审计不可写，核实共同提交或失败，必要时返回 503，不能提前报成功。
- [ ] 本地交接、远端发许可、自动回滚和启动补写无法持久记录时等待。已下发不推定取消，已开始可完成并本机留证。
- [ ] 已获权普通只读、业务转发、独立续期和运维离线应急按原规则继续，标明管理限制，核查敏感值在写入前已排除。
- [ ] 恢复后区分原请求重送、自动尝试、手动重试、补报及更正，补录来源时间与缺口。先重新核权、核清未决及现场，再恢复推进。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [11.02 审计中断](../spec.md#11-审计与灾难恢复)　沿一项变更核对全局审计、环境审计和各角色可见的脱敏结果。区分重送、自动重试、手动重试、迟到证据和追加更正。检查写入前已排除敏感值。中断审计，验证需要审计的保存与授权不能提交，新的下发、自动回滚和补写均等待。已开始的执行留本机证据，恢复后补录来源、时间及缺口，先核权再继续。
  - 协作票　[T25](25-offline-host-commit.md)、[T32](32-execution-permit.md)、[T35](35-startup-repair-retry.md)、[T38](38-automatic-rollback.md)、[T40](40-manual-retry-rollback.md)、[T76](76-host-history.md)、[T86](86-audit-visibility.md)
- **协作取证** [08.04 恢复异常与人工动作](../spec.md#8-原子生效与回滚)，由 [T103](103-recovery-failures.md) 负责整项验收。

## 对应用户故事

- [故事 39](../spec.md#故障恢复与追溯)　作为环境管理员，我希望关联确认、许可、执行、现场报告和更正，以便迟到证据不会篡改历史判断。

## 开发顺序

- 功能开发，建议第 16 批。可并行的同批票有 [T52](52-forwarding-attribution.md)、[T59](59-build-migration.md)、[T75](75-redirect-fragments.md)、[T80](80-instance-replacement.md)、[T92](92-material-retention.md)、[T98](98-batch-parity.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T88](88-emergency-access-restriction.md)、[T103](103-recovery-failures.md)

## 规格与决策来源

- 规格　[4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
