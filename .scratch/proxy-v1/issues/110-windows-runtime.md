# 110: Windows 两种架构原生运行验收

**Status:** ready-for-agent

**Blocked by:** [T107 六平台关闭 CGO 构建](107-cross-build.md)

**What to build:** 分别在 Windows amd64 与 arm64 原生环境验证主控、Agent、本地接管、文件保护和真实服务行为。

## 验收判据

- [ ] 分别记录系统、二进制及构建，检查角色与实例目录 ACL、初始密码、接入文件、密钥和受管文件权限，拒绝不符合条件的输入。
- [ ] 验证目录独占、进程异常释放以及原子替换前后可见结果，损坏或提交矛盾不能作为可信启动依据。
- [ ] 在每种架构运行主控和 Agent，完成本地接管、条件应用和真实后端请求，核对正常退出不导致 Caddy 停止。浏览器跳过不能替代原生运行证据。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 集成验收，建议第 22 批。可并行的同批票有 [T108](108-linux-arm64-runtime.md)、[T109](109-macos-runtime.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.4 发布判定](../spec.md#54-发布判定) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
