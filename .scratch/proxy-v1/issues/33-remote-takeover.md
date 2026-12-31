# 33: 远端接管、完整验证与结果补报

**Status:** ready-for-agent

**Blocked by:** [T30 原子提交实例恢复材料](30-recovery-materials.md)、[T32 远端领取任务与一次性执行许可](32-execution-permit.md)

**What to build:** 未安装本机 Caddy 的主控可以通过 Agent 管理远端，用户在两个入口都能看见一次应用从接管到可独立重启的经过。

## 验收判据

- [ ] 仅允许已激活、通过接管核验并单独获授权的当前绑定取用目标。无人登录、无隧道时轮询能独立完成下发。
- [ ] 共用本地执行方的条件切换、读回、连续验证和恢复材料提交规则，逐项写入各自重新核权，Agent 不访问主控数据库。
- [ ] 本机先记录结果再报告。切断主控后保持业务，重连先核实原操作，可信连续记录可采纳，缺段重新观察，补报不重复加载。
- [ ] 从全新目录复跑交互及后台初始化、改密、重启和纯远端接管。核对保存、进度、现场和独立重启条件各自有证据。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [01.01 初始化中断](../spec.md#1-首次启动与实例接管)　在空目录分别用交互终端和后台启动，交付初始密码前后中断并重启。只创建一个 `admin`，交互首次显示一次，后台仅报私有文件路径。强制改密后检查文件清理，清理失败也不能再用旧密码。初始化记录矛盾时进入受限恢复。无本机 Caddy 也能管理远端。
  - 协作票　[T07](07-proxy-server-command.md)、[T09](09-initial-administrator.md)、[T10](10-user-sessions.md)、[T17](17-agent-activation.md)
- **协作取证** [04.02 通道和诊断](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [06.03 部分就绪和到期](../spec.md#6-https-与信任管理)，由 [T66](66-acme-renewal.md) 负责整项验收。
- **协作取证** [06.06 换证与信任过渡](../spec.md#6-https-与信任管理)，由 [T68](68-remote-certificate-repair.md) 负责整项验收。
- **协作取证** [08.05 恢复与重启证据](../spec.md#8-原子生效与回滚)，由 [T39](39-rollback-outcomes.md) 负责整项验收。
- **协作取证** [09.01 跳过未下发版本](../spec.md#9-断线与独立重启)，由 [T34](34-offline-reconciliation.md) 负责整项验收。
- **协作取证** [09.02 乱序观测](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [09.03 中断与许可](../spec.md#9-断线与独立重启)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [12.04 进程行为](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。

## 对应用户故事

- [故事 2](../spec.md#管理与接入)　作为主机运维人员，我希望在没有本机 Caddy 时也能启动主控，以便只管理远端环境。

## 开发顺序

- 功能开发，建议第 11 批。可并行的同批票有 [T36](36-startup-file-anomaly.md)、[T40](40-manual-retry-rollback.md)、[T45](45-http-websocket.md)、[T61](61-existing-certificate.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T34](34-offline-reconciliation.md)、[T39](39-rollback-outcomes.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T66](66-acme-renewal.md)、[T68](68-remote-certificate-repair.md)

## 规格与决策来源

- 规格　[4.2 命令和启动](../spec.md#42-命令和启动) · [4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
