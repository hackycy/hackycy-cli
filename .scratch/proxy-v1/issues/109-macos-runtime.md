# 109: macOS 两种架构原生运行验收

**Status:** ready-for-agent

**Blocked by:** [T107 六平台关闭 CGO 构建](107-cross-build.md)

**What to build:** 分别在 macOS amd64 和 arm64 原生环境验收主控、Agent 与本地实例接管，每种架构独立留证。

## 验收判据

- [ ] 每个目标核对实际系统、原生二进制和 Caddy 构建，检查默认状态目录、私有权限、实例互斥及实际启动来源。
- [ ] 分别运行两种角色，验证本地只读检查与显式接管、远端出站登记和管理连接，禁止两条路径同时写同一实例。
- [ ] 提交一项变更并由客户端复验真实转发。信号退出管理进程，验证资源释放及 Caddy 继续服务，分别记录两种架构的结果。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 集成验收，建议第 22 批。可并行的同批票有 [T108](108-linux-arm64-runtime.md)、[T110](110-windows-runtime.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.4 发布判定](../spec.md#54-发布判定) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
