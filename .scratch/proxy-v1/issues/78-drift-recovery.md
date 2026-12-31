# 78: 配置漂移与多项暂停分别修复

**Status:** ready-for-agent

**Blocked by:** [T36 启动文件异常与管理员确认修复](36-startup-file-anomaly.md)、[T41 禁用和重新启用环境](41-disable-environment.md)、[T57 管理员受限原生字段与生成结果](57-restricted-native-options.md)、[T63 共享已有证书换版与失败恢复](63-certificate-replacement.md)、[T77 实际等效、免重载与配置收敛](77-revision-equivalence.md)

**What to build:** 手改现场后用户能继续保存业务意图，管理员核对基线、运行与最新期望的差异后再逐项恢复。

## 验收判据

- [ ] 先排除未决写入、已知受管切换、正常重启、应急与证据矛盾。只在运行偏离同绑定基线且无已知解释时认定漂移，暂停本环境所有自动写入。
- [ ] 分列表单可表达、受限入口可表达、无法表达的效果，遮蔽未知值。可保持现场、手动重建或确认放弃已展示差异，不导入现场配置。
- [ ] 确认绑定现任身份、实例、代次、路径、材料、所见运行和最新目标。任一相关条件改变须重核，恢复使用最新根条件并读回。
- [ ] 禁用、启动文件异常、证书文件异常和漂移分别确认、修复、验证、解除。禁止跳过身份冲突或未决写入，仍有整版阻断不自动写入。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [07.12 漂移与确认失效](../spec.md#7-配置变更与并发)　仅格式改变不建版。仅服务改名建版，核实材料、运行和启动内容等效且无未决写入后免重载，保留实际加载记录。换证须应用新引用。外部更改运行配置并排除在途变更后，甲暂停自动下发，仍可保存。管理员确认恢复后分别改变运行配置和目标版本，原确认均失效，重新核对前不得覆盖。禁用、漂移、启动文件异常并存时逐项解除。
  - 协作票　[T36](36-startup-file-anomaly.md)、[T41](41-disable-environment.md)、[T57](57-restricted-native-options.md)、[T63](63-certificate-replacement.md)、[T77](77-revision-equivalence.md)
- **协作取证** [08.04 恢复异常与人工动作](../spec.md#8-原子生效与回滚)，由 [T103](103-recovery-failures.md) 负责整项验收。

## 对应用户故事

- [故事 31](../spec.md#故障恢复与追溯)　作为环境管理员，我希望手改现场得到保留，并能逐项确认修复，以免重连后被自动覆盖。

## 开发顺序

- 功能开发，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T96](96-environment-unfreeze.md)、[T103](103-recovery-failures.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.7 用户 API](../spec.md#47-用户-api) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
