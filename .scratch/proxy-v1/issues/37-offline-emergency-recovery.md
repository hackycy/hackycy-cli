# 37: 离线应急恢复与重连后的放行

**Status:** ready-for-agent

**Blocked by:** [T35 启动材料补写与正常断电恢复](35-startup-repair-retry.md)、[T36 启动文件异常与管理员确认修复](36-startup-file-anomaly.md)

**What to build:** 在两端管理进程均离线时，运维可显式选用同一实例上一套可信材料恢复服务。重连后仍由环境管理员决定何时恢复自动下发。

## 验收判据

- [ ] 分别复现 V11 已加载但 V10 完整、V11 完整提交仅丢上报、替换后提交记录矛盾的断电结果，独立核实启动版本或拒启依据。
- [ ] 仅允许明确选择上一份不同且已验证的完整材料，经本机归属和依赖检查后恢复。无可信材料继续等待，不能跨实例拼装。
- [ ] 本机记录执行人或来源、时间、原因、检查、版本和结果，客户端复核实际转发，重新连接补报并保留原期望。
- [ ] 管理员核对最新目标并确认后才可恢复自动下发，禁用等其他限制仍生效，补报不能被当成自动回滚成功。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- [ ] **最终验收** [09.05 断电和应急](../spec.md#9-断线与独立重启)　同时停主控和 Agent，持续请求验证已有转发。令 V11 已加载而 V10 仍是完整启动版，断电从 V10 启动。V11 已完整提交仅丢上报则从 V11 启动并复核。替换后提交依据矛盾或启动文件被改，运行中保留转发并停写，重启前拒绝加载。运维显式恢复上一份可信材料，重连须补报并等管理员确认。
  - 协作票　[T02](02-caddy-recovery-restart.md)、[T30](30-recovery-materials.md)、[T31](31-independent-startup.md)、[T35](35-startup-repair-retry.md)、[T36](36-startup-file-anomaly.md)

## 对应用户故事

- [故事 34](../spec.md#故障恢复与追溯)　作为主机运维人员，我希望两端管理进程都离线时能核实启动材料并显式应急恢复，以便只用本实例可靠的版本恢复转发。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T48](48-forwarding-rewrite.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)、[T84](84-environment-deletion.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T96](96-environment-unfreeze.md)、[T102](102-agent-resilience.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
