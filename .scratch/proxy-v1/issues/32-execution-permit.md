# 32: 远端领取任务与一次性执行许可

**Status:** ready-for-agent

**Blocked by:** [T22 远端轮询、管理会话接替与失联](22-agent-polling.md)、[T28 本地写入中断与未决写入核实](28-unresolved-local-write.md)

**What to build:** Agent 可通过轮询领取指定尝试、准备内容并申请仅供一项写入的一次性许可，主控和执行方均可追溯中断点。

## 验收判据

- [ ] 每次领取、取材料和申请许可分别核权，准备可取消，记录可能送达的材料。重复领取只返回原进度或结果。
- [ ] 写前读回现场，主控持久记录授权与审计后签发，签发即下发。许可绑定环境、实例、代次、当前会话、尝试、内容和预期现场。
- [ ] 签发后 10 秒内开始，意图及许可关系先落盘。未开始即过期、重启或会话失效均放弃，已开始不因到期中断，下一项重新核权。
- [ ] 中断许可响应、传输或执行，保留未决写入。即使读到旧版也只核实，取得可靠结束依据和当前执行方新读回后才继续。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [02.03 撤权时点](../spec.md#2-用户与权限)，由 [T43](43-authorization-at-dispatch.md) 负责整项验收。
- **协作取证** [04.02 通道和诊断](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.01 跳过未下发版本](../spec.md#9-断线与独立重启)，由 [T34](34-offline-reconciliation.md) 负责整项验收。
- **协作取证** [09.03 中断与许可](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [11.02 审计中断](../spec.md#11-审计与灾难恢复)，由 [T87](87-audit-interruption.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 10 批。可并行的同批票有 [T19](19-agent-ca-migration.md)、[T23](23-on-demand-diagnostics.md)、[T31](31-independent-startup.md)、[T38](38-automatic-rollback.md)、[T44](44-domain-reservations.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T33](33-remote-takeover.md)

## 规格与决策来源

- 规格　[4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
