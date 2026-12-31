# 36: 启动文件异常与管理员确认修复

**Status:** ready-for-agent

**Blocked by:** [T31 无管理进程的独立启动检查](31-independent-startup.md)

**What to build:** 运维只改动启动文件后，运行服务保持原样，管理员可查看脱敏差异并对具体修复内容作确认。

## 验收判据

- [ ] 运行中复现文件缺失、损坏或不符重启恢复版本，单列启动文件异常，暂停整环境自动写入并保留获权保存。
- [ ] 并列展示运行内容、重启恢复版本和磁盘文件，运行也发生变化时另查漂移，不能凭磁盘一项认定。
- [ ] 按当前绑定、目标、观察差异及修复范围确认，条件再变必须重核。禁用、身份冲突或未决写入不能绕过。
- [ ] 修复后复核实际文件、提交依据和所有依赖，仅解除对应暂停。尚未修复时独立启动检查继续拒启。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [07.12 漂移与确认失效](../spec.md#7-配置变更与并发)，由 [T78](78-drift-recovery.md) 负责整项验收。
- **协作取证** [09.05 断电和应急](../spec.md#9-断线与独立重启)，由 [T37](37-offline-emergency-recovery.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 11 批。可并行的同批票有 [T33](33-remote-takeover.md)、[T40](40-manual-retry-rollback.md)、[T45](45-http-websocket.md)、[T61](61-existing-certificate.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T37](37-offline-emergency-recovery.md)、[T78](78-drift-recovery.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
