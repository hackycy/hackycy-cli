# 108: Linux arm64 原生运行验收

**Status:** ready-for-agent

**Blocked by:** [T107 六平台关闭 CGO 构建](107-cross-build.md)

**What to build:** 在真实 Linux arm64 系统用对应产物验证主控和 Agent 可协作，受管 Caddy 在管理进程离线时能独立启动。

## 验收判据

- [ ] 记录目标系统架构、ycy 与 Caddy 构建、权限及服务定义。实际运行主控、Agent，完成登记、授权接管与条件应用。
- [ ] 从独立客户端访问真实后端，核对转发标识、受管文件及运行结果。停管理进程验证已有业务继续。
- [ ] 用本机已提交材料独立重启 Caddy，重新核实身份、版本、监听和实际业务，重连后核对管理状态与退出行为。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 集成验收，建议第 22 批。可并行的同批票有 [T109](109-macos-runtime.md)、[T110](110-windows-runtime.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.4 发布判定](../spec.md#54-发布判定) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
