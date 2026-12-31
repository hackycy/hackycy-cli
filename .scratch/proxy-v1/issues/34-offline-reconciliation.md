# 34: 离线连续保存与追赶最新期望

**Status:** ready-for-agent

**Blocked by:** [T26 Host 完整替换、启停和删除](26-host-lifecycle.md)、[T33 远端接管、完整验证与结果补报](33-remote-takeover.md)

**What to build:** 环境甲离线时可持续提交。恢复联络后先核实在途工作，再安全推进最新期望，环境乙的变更独立执行。

## 验收判据

- [ ] 从 V10 离线保存 V11、V12，核实 V11 从未下发且 V10 可信后将旧操作标为被新版取代，原保存成功不变，只应用 V12。
- [ ] 若 V11 已加载或可能已写入，先核实旧写入、验证、恢复或补写，不因 V12 只是改名而跳过。
- [ ] 同一实例串行执行。暂时观测失败、已证实未执行的暂时写入失败及补写按 5、10、20、40、60 秒加抖动退避，封顶后继续。
- [ ] 展示每次尝试、连续失败数和下一步，自动重试沿用操作新建尝试。成功后只续办必要步骤，核对乙独立写入与转发。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [09.01 跳过未下发版本](../spec.md#9-断线与独立重启)　甲运行 V10 时令 Agent 离线，连续保存 V11、V12，确认 V11 从未下发。重连核实 V10 且无其他阻断后直接应用 V12。核对 V11 保存成功、操作显示「被新版取代」，实际写入记录中没有 V11，乙能独立完成变更。
  - 协作票　[T25](25-offline-host-commit.md)、[T26](26-host-lifecycle.md)、[T32](32-execution-permit.md)、[T33](33-remote-takeover.md)
- **协作取证** [09.04 连续观察与退避](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.06 补写与更新](../spec.md#9-断线与独立重启)，由 [T35](35-startup-repair-retry.md) 负责整项验收。

## 对应用户故事

- [故事 29](../spec.md#配置提交与访问)　作为配置编辑者，我希望离线时也能保存业务配置，并在重连后看到中间版本的去向，以便区分已保存和已生效。

## 开发顺序

- 功能开发，建议第 12 批。可并行的同批票有 [T39](39-rollback-outcomes.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T46](46-custom-paths.md)、[T49](49-backend-tls.md)、[T62](62-endpoint-verification.md)、[T71](71-redirect-responses.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T35](35-startup-repair-retry.md)

## 规格与决策来源

- 规格　[4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
