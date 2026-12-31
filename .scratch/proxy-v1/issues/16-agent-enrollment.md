# 16: Agent 前台启动与首次出站申请

**Status:** ready-for-agent

**Blocked by:** [T15 开启 Agent 入口与签发接入文件](15-enrollment-credentials.md)

**What to build:** 远端运维用前台 agent 命令从本机主动发起登记，正式私钥始终保存在本机，终端提供可供人工核对的正式公钥指纹。

## 验收判据

- [ ] 接入根命令日志、信号、启动确认和快照。--server 与首次 --enroll-file 配套，后者仅传路径，角色目录、实例目录和管理端点分别隔离。
- [ ] 拒绝必要文件缺失、普通用户可读、地址不符或校验失败。首个出站连接即双向认证，不开启 Web 或入站管理端口。
- [ ] 本机生成并持久保存正式密钥，首次有效申请绑定唯一公钥，重试不换公钥或延长期限，临时身份不能领任务、业务材料或开隧道。
- [ ] 输出登记状态、环境、主控连接和本机 Caddy 可达性。主控不可达退避，启动输出失败清理本角色资源，退出不停止 Caddy。
- [ ] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [04.01 登记、续期与吊销](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [12.01 工程回归](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。
- **协作取证** [12.04 进程行为](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 7 批。可并行的同批票有 [T26](26-host-lifecycle.md)、[T27](27-authorized-takeover.md)、[T76](76-host-history.md)、[T90](90-consistent-backup.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T17](17-agent-activation.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D03 远端接入调研](../../proxy-control-plane/issues/03-edge-evidence.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
- [远端接入调研](../../proxy-control-plane/research/edge-transport.md)仅作参考，轮询与隧道分别强制 mTLS。
