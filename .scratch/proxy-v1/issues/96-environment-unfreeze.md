# 96: 恢复后逐环境核实与解冻

**Status:** ready-for-agent

**Blocked by:** [T37 离线应急恢复与重连后的放行](37-offline-emergency-recovery.md)、[T78 配置漂移与多项暂停分别修复](78-drift-recovery.md)、[T95 恢复环境归属与重建 Agent 信任](95-restore-agent-trust.md)

**What to build:** 环境管理员可逐环境比较备份期望、可信历史与真实运行现场，在确认最新目标后独立恢复该环境下发。

## 验收判据

- [ ] 核查本地与远端实例身份、管理路径、代次、旧请求是否还能生效、启动来源、运行、材料和应急记录。无法证明原管理关系时沿用首次接管限制。
- [ ] 并列展示备份 V10、现场 V12、缺失历史和风险，保持 V12 转发。可恢复更新可信备份、手动重建意图另存或明确接受放弃差异。
- [ ] 禁止自动反推、导入私钥或补造历史。现任管理员确认后再核权、核现场、依赖和所有阻断，写前使用最新根 ETag，现场变化重新确认。
- [ ] 中断保留已核进度，甲解冻不解除乙。按环境恢复查询和管理台核对责任人、差异、待办及恢复后实际验证结果。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [03.01 身份、生命周期和隔离](../spec.md#3-多环境隔离)，由 [T104](104-disaster-drill.md) 负责整项验收。
- **协作取证** [07.05 事务与幂等](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [11.06 落后备份](../spec.md#11-审计与灾难恢复)，由 [T104](104-disaster-drill.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 42](../spec.md#故障恢复与追溯)　作为总控管理员，我希望主控备份恢复后重新核权、重建接入信任并逐环境解冻，以免旧备份覆盖仍在工作的实例。

## 开发顺序

- 功能开发，建议第 20 批。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T97](97-replay-boundaries.md)、[T104](104-disaster-drill.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
