# 19: Agent 接入 CA 换代和失信处理

**Status:** ready-for-agent

**Blocked by:** [T18 Agent 续期、过期与独立吊销](18-agent-renewal-revocation.md)

**What to build:** 总控管理员能在接入 CA 临期时显式迁移所有在线 Agent，在信任丢失或泄露时按不同风险恢复接入。

## 验收判据

- [ ] 入口服务端证书自动轮换，CA 临期告警并允许总控显式启动短期双信任。
- [ ] 通过原可信连接交付新 CA 和证书，逐 Agent 记录进度。中断后续办，切换完成重启不恢复停用信任。
- [ ] 超期未迁移者重新登记，CA 丢失要求人工恢复可信材料或重登。泄露立即停信，无双信任过渡，不借旧 CA 签发新信任。
- [ ] 核对正常轮换、失信及主控备份恢复的入口提示，后者始终要求全部远端重新登记。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [04.01 登记、续期与吊销](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 10 批。可并行的同批票有 [T23](23-on-demand-diagnostics.md)、[T31](31-independent-startup.md)、[T32](32-execution-permit.md)、[T38](38-automatic-rollback.md)、[T44](44-domain-reservations.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T95](95-restore-agent-trust.md)、[T102](102-agent-resilience.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
