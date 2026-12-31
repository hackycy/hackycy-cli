# 77: 实际等效、免重载与配置收敛

**Status:** ready-for-agent

**Blocked by:** [T54 显式共享、修改与改回独立地址](54-shared-backends.md)、[T65 自动 HTTPS 离线筛选与首次签发](65-automatic-https.md)

**What to build:** 只改共享服务显示名时，用户能看清为什么期望版本前进而实际加载和重启材料未变，以及配置是否已收敛。

## 验收判据

- [ ] 格式或对象键序变化不建版。服务改名建版留审计，离线先等待，核实当前绑定、实际构建、已验证完整运行内容、材料版本和启动内容等效。
- [ ] 排除未决写入、失败停推及待恢复工作后免重载，不再等 60 秒，不挤掉上一套不同材料。仅 JSON 相同不得通过。
- [ ] 从 V10 改名为 V11，期望、基线、最后可用可为 V11，实际加载和重启恢复保留 V10 及等效依据。未完成验证或失联不得推定。
- [ ] 按 §4.16 全部条件判收敛，单列证书待签发、路径无流量及管理暂停。回滚到旧版显示期望未达成，历史未知且已排除迟到风险不单独阻止收敛。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [07.13 版本等效与收敛](../spec.md#7-配置变更与并发)　对照 `GET /status`、原变更操作与管理台。V11 只改名但离线时显示等待核实，确认与 V10 等效后，期望、基线和最后可用版本可为 V11，实际加载和重启恢复仍为 V10，显示「已收敛，无需重载」。新域名待签发或路径无流量时，若运行验证、启动材料和其他收敛条件均满足，配置可已收敛，证书待就绪和转发未验证仍单列。
  - 协作票　[T29](29-runtime-verification.md)、[T30](30-recovery-materials.md)、[T54](54-shared-backends.md)、[T65](65-automatic-https.md)
- **协作取证** [07.12 漂移与确认失效](../spec.md#7-配置变更与并发)，由 [T78](78-drift-recovery.md) 负责整项验收。

## 对应用户故事

- [故事 30](../spec.md#故障恢复与追溯)　作为用户，我希望看到实际加载、配置基线、重启恢复版本与最后可用版本，以便评估当前转发和断电风险。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T37](37-offline-emergency-recovery.md)、[T48](48-forwarding-rewrite.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T84](84-environment-deletion.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T78](78-drift-recovery.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
