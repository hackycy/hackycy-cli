# 102: 多主机 Agent 身份、通道与断线验收

**Status:** ready-for-agent

**Blocked by:** [T19 Agent 接入 CA 换代和失信处理](19-agent-ca-migration.md)、[T23 本地即时诊断与反向管理隧道](23-on-demand-diagnostics.md)、[T37 离线应急恢复与重连后的放行](37-offline-emergency-recovery.md)、[T42 同机切换管理路径与身份冲突](42-management-path-switch.md)、[T45 单地址 HTTP 反向代理与 WebSocket](45-http-websocket.md)、[T66 部分就绪、失败重试与独立续期](66-acme-renewal.md)

**What to build:** 在独立远端主机关闭入站管理通路，贯穿身份、报到、诊断和执行中断，复验原有自动化与多主机故障场景。

## 验收判据

- [ ] 复跑一次性交付、指纹确认、断线续办、激活、续期、过期、吊销、正常 CA 换代和立即停信，核对当前会话唯一性。
- [ ] 无人登录且无隧道时完成下发与报告。并发诊断逐人撤权，检查 15 秒建连、60 秒空闲、30 秒无报到时关闭，诊断不能代替写后检查。
- [ ] 对配置、证书、启动材料制造同会话乱序、旧会话补报、时钟不可信与过期。覆盖签发、送达、开始、结果落盘与上报中断，不重复执行。
- [ ] 在 10 秒许可和连续观察间隔边界、60 秒观察期与过期点取证，分别核对两类退避、真实断电恢复、已有转发和乙的独立推进。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [04.01 登记、续期与吊销](../spec.md#4-agent-接入与通信)　核对一次性凭据默认 30 分钟、正式公钥指纹与单独接管授权。另一公钥不能续办，签发人失权使待确认申请失效。确认后断线，同一身份在原期限内可领同一张证书。激活后临时身份失效。检查 90 天证书提前 30 天续期、新连接成功后旧连接失权、过期重新登记、仅吊销 Agent 时原绑定代次不变。正常 CA 换代验证短期双信任，泄露时立即停信。管理中断不停止转发。
  - 协作票　[T15](15-enrollment-credentials.md)、[T16](16-agent-enrollment.md)、[T17](17-agent-activation.md)、[T18](18-agent-renewal-revocation.md)、[T19](19-agent-ca-migration.md)、[T42](42-management-path-switch.md)
- [ ] **最终验收** [04.02 通道和诊断](../spec.md#4-agent-接入与通信)　关闭远端入站管理通路，无人登录且隧道不可用时仍能轮询、下发、读回、报告。诊断等候建连最多 15 秒，空闲 60 秒关闭。多人共用时撤销一人仅停止其访问。隧道仍通但 30 秒无有效报到须判失联并关闭。接替会话后旧回执只补历史，即时诊断也不能确认变更。本地和远端均限预定义操作。
  - 协作票　[T21](21-local-observations.md)、[T22](22-agent-polling.md)、[T23](23-on-demand-diagnostics.md)、[T32](32-execution-permit.md)、[T33](33-remote-takeover.md)
- [ ] **最终验收** [09.02 乱序观测](../spec.md#9-断线与独立重启)　同一管理会话内先后启动两次检查，让后一次结果先到。分别对配置、证书和启动材料验证，旧结果只能补历史，不能覆盖新结论或延长有效期。用原检查时间核对过期，时间不可信时留历史并重新检查。切换会话后不沿用旧会话的检查顺序。
  - 协作票　[T21](21-local-observations.md)、[T22](22-agent-polling.md)、[T33](33-remote-takeover.md)、[T62](62-endpoint-verification.md)、[T66](66-acme-renewal.md)
- [ ] **最终验收** [09.03 中断与许可](../spec.md#9-断线与独立重启)　分别在许可签发、请求送达、实际写入及上报前后断线或丢回执。未开始的 10 秒许可过期即弃，已开始仍查结果。重复领取不重复执行。仅凭超时、重连或读回旧版不能排除迟到写入。核实旧执行方和请求已终止或确定未执行，再由当前执行方重查现场。写前检查、迟到报告不更新当前结论。
  - 协作票　[T28](28-unresolved-local-write.md)、[T32](32-execution-permit.md)、[T33](33-remote-takeover.md)、[T42](42-management-path-switch.md)
- [ ] **最终验收** [09.04 连续观察与退避](../spec.md#9-断线与独立重启)　观察期每 5 秒检查，间隔恰好 10 秒且证据完整可继续，超过 10 秒或缺段须重新观察完整 60 秒，不重载。仅主控断线而本机记录完整可采纳。报到正常但 60 秒无新观测仍过期。分别核对轮询和协调重试的退避、抖动与上限，正常重连只续办必要步骤。
  - 协作票　[T21](21-local-observations.md)、[T22](22-agent-polling.md)、[T29](29-runtime-verification.md)、[T34](34-offline-reconciliation.md)、[T35](35-startup-repair-retry.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 开发顺序

- 集成验收，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D03 远端接入调研](../../proxy-control-plane/issues/03-edge-evidence.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
