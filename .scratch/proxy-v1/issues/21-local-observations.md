# 21: 本机周期观测与现场状态查询

**Status:** ready-for-agent

**Blocked by:** [T20 本机实例只读检查与构建准入](20-instance-preflight.md)

**What to build:** 在环境状态中查看本机最近现场和证据有效期，即使 Caddy 不可达，管理进程仍运行并安排重新观测。

## 验收判据

- [ ] 每 30 秒检查运行配置和受管材料，保存、重连、启用后立即安排。状态查询只读已有结果，不触发即时诊断。
- [ ] 按检查开始顺序分类采纳，附检查位置、时间、接收时间、年龄、最近成功和时钟可信度。旧检查只能补历史。
- [ ] 明确失败立即显示对应项未知，60 秒无新观测过期，时钟不可信时重查。保留最后结果，不据此宣告停服或漂移。
- [ ] 分别显示期望、实际加载、基线、重启恢复、最后可用、暂停、待办及获权动作，无证据处给出原因。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [01.03 接管资格](../spec.md#1-首次启动与实例接管)，由 [T27](27-authorized-takeover.md) 负责整项验收。
- **协作取证** [04.02 通道和诊断](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.02 乱序观测](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.04 连续观察与退避](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 6 批。可并行的同批票有 [T14](14-authorization-events.md)、[T15](15-enrollment-credentials.md)、[T25](25-offline-host-commit.md)、[T60](60-staged-certificate-material.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T22](22-agent-polling.md)、[T27](27-authorized-takeover.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
