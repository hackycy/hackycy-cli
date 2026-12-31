# 42: 同机切换管理路径与身份冲突

**Status:** ready-for-agent

**Blocked by:** [T18 Agent 续期、过期与独立吊销](18-agent-renewal-revocation.md)、[T33 远端接管、完整验证与结果补报](33-remote-takeover.md)

**What to build:** 管理员可在核实同一实例后切换本地与远端管理路径，或在原机更换 Agent，不让两条路径同时获得写权。

## 验收判据

- [ ] 核查实例持久身份、进程、目录和原绑定历史，先撤旧再启新，核清原未决写入后才允许恢复原基线。
- [ ] 仅 Agent 身份丢失、过期或吊销时重新登记，可信原实例沿用原绑定代次。地址变化、正常重启或升级须重新核实现场。
- [ ] 从两机同时使用同一有效身份或让管理端错指，暂停相关写入并告警。重复登记不能抢占，已撤销身份只补原历史。
- [ ] 完整克隆且原机离线时说明识别限制，已知迁移或实例身份丢失走换机。核对多实例各自目录和唯一可写路径。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [02.03 撤权时点](../spec.md#2-用户与权限)，由 [T43](43-authorization-at-dispatch.md) 负责整项验收。
- **协作取证** [03.01 身份、生命周期和隔离](../spec.md#3-多环境隔离)，由 [T104](104-disaster-drill.md) 负责整项验收。
- **协作取证** [04.01 登记、续期与吊销](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.03 中断与许可](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [10.01 先撤旧再启新](../spec.md#10-换机与旧机处置)，由 [T80](80-instance-replacement.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 10](../spec.md#管理与接入)　作为环境管理员，我希望能单独吊销 Agent 并重新核实原实例，以便在不换机时保留可靠的绑定和配置基线。

## 开发顺序

- 功能开发，建议第 12 批。可并行的同批票有 [T34](34-offline-reconciliation.md)、[T39](39-rollback-outcomes.md)、[T41](41-disable-environment.md)、[T46](46-custom-paths.md)、[T49](49-backend-tls.md)、[T62](62-endpoint-verification.md)、[T71](71-redirect-responses.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T43](43-authorization-at-dispatch.md)、[T79](79-unbind-rebind.md)、[T102](102-agent-resilience.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
