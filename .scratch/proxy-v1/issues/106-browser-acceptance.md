# 106: Linux amd64 真实浏览器验收

**Status:** ready-for-agent

**Blocked by:** [T39 回滚受阻、回执丢失与恢复证据](39-rollback-outcomes.md)、[T43 提交、人工确认与下发时点撤权](43-authorization-at-dispatch.md)、[T52 代理转发错误与观察期故障归因](52-forwarding-attribution.md)、[T59 构建升级与生成器迁移](59-build-migration.md)、[T66 部分就绪、失败重试与独立续期](66-acme-renewal.md)、[T67 四种 HTTPS 运行与回滚结果](67-https-rollback.md)、[T85 完整网址、摘要与临时输入隐私](85-redirect-privacy.md)、[T89 审计保留期调整与受保护证据清理](89-audit-retention.md)、[T92 运行与恢复依赖下的材料清理](92-material-retention.md)、[T96 恢复后逐环境核实与解冻](96-environment-unfreeze.md)

**What to build:** 在 Linux amd64 用真实浏览器和已组装二进制检查三个服务，复跑管理台代表场景并和直接 API 核对同一事实。

## 验收判据

- [ ] 执行 make acceptance-web，实际启动 diff、fs 和 proxy server，检查入口、动态资源、协议响应、操作与退出，不能只访问静态检查服务或原型。
- [ ] 覆盖登录改密、按权切换、深链多标签、Host 单页预览提交、批量撤下与确认、共享服务、证书、诊断、历史和恢复代表流程。
- [ ] 核对丢响应、失权、聚焦、通知重连和现场未知时的界面，逐项比对脚本可查询的请求、版本、操作、现场与禁止副作用。
- [ ] 记录浏览器、平台、构建、代表场景和关联结果。Windows 当前跳过不计通过，Linux amd64 必须实际执行。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [12.02 浏览器](../spec.md#12-cli-与-web-兼容性)　运行 `make acceptance-web`，通过真实浏览器启动并访问组装后的 diff、fs 和 proxy server，核对资源、API、交互及退出。在管理台走完上述核心流程。静态页面、原型或模拟服务不能替代。当前 Windows 会跳过此项，完整浏览器验收在 Linux amd64 执行，跳过不能记作通过。
  - 协作票　[T08](08-embedded-console.md)、[T10](10-user-sessions.md)、[T12](12-environment-workspace.md)、[T14](14-authorization-events.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 开发顺序

- 集成验收，建议第 21 批。可并行的同批票有 [T97](97-replay-boundaries.md)、[T104](104-disaster-drill.md)、[T105](105-engineering-regression.md)、[T107](107-cross-build.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [5.4 发布判定](../spec.md#54-发布判定) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
