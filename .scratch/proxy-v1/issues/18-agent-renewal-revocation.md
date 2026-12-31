# 18: Agent 续期、过期与独立吊销

**Status:** ready-for-agent

**Blocked by:** [T17 指纹核对、断线续办与身份激活](17-agent-activation.md)

**What to build:** 已激活的 Agent 可安全续期，管理员可单独吊销 Agent 并保留可信实例的原绑定及基线。

## 验收判据

- [ ] 正式证书有效 90 天，提前 30 天以有效身份申请并在本机生成新密钥，禁用环境仍可续期。
- [ ] 新证落盘并成功连接后切换，旧证及连接立即失权。失败告警退避且不延长有效期，过期后拒绝接入。
- [ ] 单独吊销关闭连接和隧道，旧身份不得取任务、材料或刷新当前状态，已确认撤销的身份启动失败，不自动替换。
- [ ] 重新登记后须核实原实例和未决写入，不能仅凭 Agent ID 变化另建绑定。跨环境迁移先撤旧身份。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [04.01 登记、续期与吊销](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 9](../spec.md#管理与接入)　作为远端运维人员，我希望 Agent 只主动出站、断线能续办登记和换证，以便无需开放入站管理端口。

## 开发顺序

- 功能开发，建议第 9 批。可并行的同批票有 [T22](22-agent-polling.md)、[T30](30-recovery-materials.md)、[T70](70-redirect-cycle-preview.md)、[T94](94-restore-authorization.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T19](19-agent-ca-migration.md)、[T42](42-management-path-switch.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
