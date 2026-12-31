# 38: 首次失败与整版自动回滚

**Status:** ready-for-agent

**Blocked by:** [T28 本地写入中断与未决写入核实](28-unresolved-local-write.md)、[T30 原子提交实例恢复材料](30-recovery-materials.md)

**What to build:** 实际切换引起可确认的运行故障时，控制面按当前绑定恢复最后可用整版，保留用户最新期望和失败依据。

## 验收判据

- [ ] 首次加载被拒且初始化仍可信时无须回滚。首次已切换后失败而无最后可用版本时保留现场告警停写，不恢复空模板。
- [ ] 另建关联恢复操作，复核管理权、审计、当前失败配置及当前绑定最后可用版本的完整依赖，不能选其他实例或更老版本。
- [ ] 排除未决写入，重新取得根条件，整份写回并读回，重做运行、启动和原故障项验证。已在恢复目标则仅复核。
- [ ] 失败的实际内容和材料停推，忽略换名、排版、换文件名、重传相同材料或只换构建的差异。恢复不改 V11 或更新的 V12 期望。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [08.02 错误归因](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [08.03 四种 HTTPS 结果](../spec.md#8-原子生效与回滚)，由 [T67](67-https-rollback.md) 负责整项验收。
- **协作取证** [08.05 恢复与重启证据](../spec.md#8-原子生效与回滚)，由 [T39](39-rollback-outcomes.md) 负责整项验收。
- **协作取证** [11.02 审计中断](../spec.md#11-审计与灾难恢复)，由 [T87](87-audit-interruption.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 10 批。可并行的同批票有 [T19](19-agent-ca-migration.md)、[T23](23-on-demand-diagnostics.md)、[T31](31-independent-startup.md)、[T32](32-execution-permit.md)、[T44](44-domain-reservations.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T39](39-rollback-outcomes.md)、[T40](40-manual-retry-rollback.md)、[T41](41-disable-environment.md)、[T52](52-forwarding-attribution.md)、[T63](63-certificate-replacement.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D02 Caddy 证据](../../proxy-control-plane/issues/02-caddy-evidence.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
