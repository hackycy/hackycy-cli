# 105: CLI、架构及既有工程回归

**Status:** ready-for-agent

**Blocked by:** [T39 回滚受阻、回执丢失与恢复证据](39-rollback-outcomes.md)、[T43 提交、人工确认与下发时点撤权](43-authorization-at-dispatch.md)、[T52 代理转发错误与观察期故障归因](52-forwarding-attribution.md)、[T59 构建升级与生成器迁移](59-build-migration.md)、[T66 部分就绪、失败重试与独立续期](66-acme-renewal.md)、[T67 四种 HTTPS 运行与回滚结果](67-https-rollback.md)、[T85 完整网址、摘要与临时输入隐私](85-redirect-privacy.md)、[T89 审计保留期调整与受保护证据清理](89-audit-retention.md)、[T92 运行与恢复依赖下的材料清理](92-material-retention.md)、[T96 恢复后逐环境核实与解冻](96-environment-unfreeze.md)

**What to build:** 从组装后的 ycy 和仓库现有检查入口核实新增命令、服务生命周期和工程依赖，保证 fs 与 diff 行为保持兼容。

## 验收判据

- [ ] 运行 make check 并审阅普通与 acceptance 包清单、依赖方向、Web 消费者及命令树、帮助、参数和补全快照的实际变化。
- [ ] 用真实二进制验证 proxy 帮助、server 与 agent 前台参数、诊断等级和格式、静默、信号退出、监听失败和启动呈现失败后的释放。
- [ ] 逐一移除必需页面，核对两角色都拒启。运行不需要 Node.js，Agent 无入站管理监听，退出不停止 Caddy。
- [ ] 复查开发转发、资源图、页面精确范围、缓存和安全响应头，API、SSE、缺资源和错误方法无 HTML 兜底，fs 和 diff 的原验收无非预期变化。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [12.01 工程回归](../spec.md#12-cli-与-web-兼容性)　运行 `make check`。扩展包清单、依赖方向和资源使用者检查，审阅命令树、帮助、参数和补全快照变化。资源图和路由矩阵须覆盖 proxy 页面入口、动态资源、深链、缓存、安全响应头、方法与错误，API 和订阅不能返回页面。保留 fs、diff 的既有行为。
  - 协作票　[T07](07-proxy-server-command.md)、[T08](08-embedded-console.md)、[T16](16-agent-enrollment.md)
- [ ] **最终验收** [12.04 进程行为](../spec.md#12-cli-与-web-兼容性)　直接执行 `ycy proxy` 显示帮助。分别启动 `server` 与 `agent` 核对参数、监听、脱敏输出、日志及信号退出。缺少任一必需页面两者均拒启。Agent 无管理台监听、无需 Node.js，退出不停止 Caddy。
  - 协作票　[T07](07-proxy-server-command.md)、[T08](08-embedded-console.md)、[T09](09-initial-administrator.md)、[T15](15-enrollment-credentials.md)、[T16](16-agent-enrollment.md)、[T22](22-agent-polling.md)、[T33](33-remote-takeover.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 对应用户故事

- [故事 1](../spec.md#管理与接入)　作为主机运维人员，我希望分别以前台命令运行主控和 Agent，以便用现有服务管理器独立守护三个进程。

## 开发顺序

- 集成验收，建议第 21 批。可并行的同批票有 [T97](97-replay-boundaries.md)、[T104](104-disaster-drill.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [5.4 发布判定](../spec.md#54-发布判定) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
