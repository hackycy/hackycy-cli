# 22: 远端轮询、管理会话接替与失联

**Status:** ready-for-agent

**Blocked by:** [T17 指纹核对、断线续办与身份激活](17-agent-activation.md)、[T21 本机周期观测与现场状态查询](21-local-observations.md)

**What to build:** 远端 Agent 靠出站轮询保持联络并报告现场。管理台分开呈现报到、隧道、本机管理端与实际转发状态。

## 验收判据

- [ ] 每 5 秒报到，每次按登记重新核对环境、身份、证书、激活、实例、代次、路径与管理会话，自报标识不能改变归属。
- [ ] 报到失败按 1、2、4 秒等加抖动退避，上限 30 秒。30 秒无有效报到判失联，即使隧道仍通也关闭并令原观测过期。
- [ ] 核实重连后才接替旧会话，每个 Agent 同时仅一个有效会话。会话切换取得新观测，不跨会话比较序号，不因重连重放写入。
- [ ] 注入同类检查倒序、时钟不可信和旧会话回执，只允许可信新证据更新当前结论。失联不改变已有转发。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [04.02 通道和诊断](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.02 乱序观测](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.04 连续观察与退避](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [12.04 进程行为](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 9 批。可并行的同批票有 [T18](18-agent-renewal-revocation.md)、[T30](30-recovery-materials.md)、[T70](70-redirect-cycle-preview.md)、[T94](94-restore-authorization.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T23](23-on-demand-diagnostics.md)、[T32](32-execution-permit.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D03 远端接入调研](../../proxy-control-plane/issues/03-edge-evidence.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [远端接入调研](../../proxy-control-plane/research/edge-transport.md)仅作参考，轮询与隧道分别强制 mTLS。
