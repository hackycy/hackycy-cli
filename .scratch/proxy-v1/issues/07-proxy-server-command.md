# 07: proxy 命令组与主控前台运行

**Status:** done

**Blocked by:** None (can start immediately)

**What to build:** 运维人员能在现有 ycy 进程中启动前台主控并可靠退出。无本机 Caddy 时仍可提供管理入口。

## 验证结果

[复现步骤与判定](../evidence/07-proxy-server-command.md) · [独立进程记录](../evidence/07-proxy-server-command.txt) · [命令与证书约定](../../../pkg/cmd/proxy/server/README.md)

macOS arm64 已验证独立主控、传输限制、失败清理和信号退出。六个发布目标均构建成功，其他平台的原生进程验收仍待执行。当前仅提供管理入口的运行响应和独立 mTLS 监听，页面、账号、Agent 登记由后续票交付。

## 验收判据

- [x] 根命令只注册 proxy 组，直接执行显示帮助。组仅负责直接子命令，server 使用自身参数、Options 和可替换运行函数，接入完整路径诊断及命令快照。
- [x] 默认 127.0.0.1:1206，支持 -a/--address、-p/--port、--state-dir、--instance-dir、--caddy-admin。仅显式 --agent-listen 才允许独立 mTLS 入口，不能开放无认证通道。
- [x] 非回环由主控直接提供 HTTPS，证书缺少或无效则非零退出。管理端限本机回环或受保护的本机 Unix Socket，记录实际选定的证书装载约定。
- [x] 仿照 fs 完成启动输出确认、取消、等待和幂等释放。监听或呈现失败清理本进程资源，信号退出不停止 Caddy，不另造守护命令。
- [x] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [01.01 初始化中断](../spec.md#1-首次启动与实例接管)，由 [T33](33-remote-takeover.md) 负责整项验收。
- **协作取证** [02.01 登录与时限](../spec.md#2-用户与权限)，由 [T14](14-authorization-events.md) 负责整项验收。
- **协作取证** [12.01 工程回归](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。
- **协作取证** [12.04 进程行为](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 1 批。可并行的同批票有 [T01](01-caddy-conditional-write.md)、[T02](02-caddy-recovery-restart.md)、[T03](03-caddy-certificate-selection.md)、[T04](04-management-endpoint-isolation.md)、[T05](05-forwarding-error-evidence.md)、[T06](06-storage-durability.md)。可立即开始。
- 直接后续票　[T08](08-embedded-console.md)、[T09](09-initial-administrator.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
