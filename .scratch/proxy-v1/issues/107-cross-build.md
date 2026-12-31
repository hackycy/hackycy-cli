# 107: 六平台关闭 CGO 构建

**Status:** ready-for-agent

**Blocked by:** [T39 回滚受阻、回执丢失与恢复证据](39-rollback-outcomes.md)、[T43 提交、人工确认与下发时点撤权](43-authorization-at-dispatch.md)、[T52 代理转发错误与观察期故障归因](52-forwarding-attribution.md)、[T59 构建升级与生成器迁移](59-build-migration.md)、[T66 部分就绪、失败重试与独立续期](66-acme-renewal.md)、[T67 四种 HTTPS 运行与回滚结果](67-https-rollback.md)、[T85 完整网址、摘要与临时输入隐私](85-redirect-privacy.md)、[T89 审计保留期调整与受保护证据清理](89-audit-retention.md)、[T92 运行与恢复依赖下的材料清理](92-material-retention.md)、[T96 恢复后逐环境核实与解冻](96-environment-unfreeze.md)

**What to build:** 发布负责人可取得同一版本的六份关闭 CGO 的交叉构建，并将每份产物准确交给目标平台运行验收。

## 验收判据

- [ ] 执行 make cross-build，保留实际 Go 工具链、源码版本、Web 构建及 CGO_ENABLED=0 证据，核对纯 Go SQLite 与平台相关依赖可构建。
- [ ] 逐项确认 linux、darwin、windows 各自 amd64、arm64 产物均成功，列出构建身份、目标组合及可复核的产物对应关系。
- [ ] 为 Linux amd64 全量场景及其他五个目标交付可识别的对应产物。交叉编译只确认构建结果，未运行平台保留待实测。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 集成验收，建议第 21 批。可并行的同批票有 [T97](97-replay-boundaries.md)、[T104](104-disaster-drill.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T108](108-linux-arm64-runtime.md)、[T109](109-macos-runtime.md)、[T110](110-windows-runtime.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [5.4 发布判定](../spec.md#54-发布判定) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
