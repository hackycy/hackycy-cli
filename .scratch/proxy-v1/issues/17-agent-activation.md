# 17: 指纹核对、断线续办与身份激活

**Status:** ready-for-agent

**Blocked by:** [T16 Agent 前台启动与首次出站申请](16-agent-enrollment.md)

**What to build:** 管理员在指定环境核对申请主机和正式公钥指纹，登记中断后可续领同一已签发证书，激活后只获得相应检查能力。

## 验收判据

- [ ] 核对环境、主机名、地址、实例与终端指纹。签发人确认前失权、临时资格过期或作废均使申请失效，另一公钥不能续办。
- [ ] 确认时重新核权，交付前保存 Agent ID、确认、指纹、证书与待激活状态。响应中断后原期限内证明同一私钥才可续领同证。
- [ ] 正式身份落盘后清理接入文件，失败告警。首次有效正式连接共同提交激活及临时凭据作废，超时未激活须重新登记。
- [ ] 双入口显示申请至激活的各阶段及可用动作。接管另行确认、另行留证，候选身份不得提前获得业务写权。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [01.01 初始化中断](../spec.md#1-首次启动与实例接管)，由 [T33](33-remote-takeover.md) 负责整项验收。
- **协作取证** [04.01 登记、续期与吊销](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 8](../spec.md#管理与接入)　作为环境管理员，我希望给远端一次性交付接入文件并亲自核对公钥指纹，以便确定接入的是预期主机。

## 开发顺序

- 功能开发，建议第 8 批。可并行的同批票有 [T28](28-unresolved-local-write.md)、[T29](29-runtime-verification.md)、[T53](53-host-batch.md)、[T69](69-redirect-input.md)、[T91](91-key-rotation.md)、[T93](93-restore-generation.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T18](18-agent-renewal-revocation.md)、[T22](22-agent-polling.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.7 用户 API](../spec.md#47-用户-api) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D03 远端接入调研](../../proxy-control-plane/issues/03-edge-evidence.md#answer) · [D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
