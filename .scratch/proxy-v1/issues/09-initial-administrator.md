# 09: 首次初始化、中断续办与本机重置

**Status:** done

**Blocked by:** [T06 SQLite、目录互斥与原子文件验证](06-storage-durability.md)、[T07 proxy 命令组与主控前台运行](07-proxy-server-command.md)

**What to build:** 运维人员在全新目录安全取得唯一初始管理员的密码，初始化中断后只续办原流程，必要时可在本机显式重置已有总控账号。

## 验证结果

[复现步骤与判定](../evidence/09-initial-administrator.md) · [专项记录](../evidence/09-initial-administrator.txt) · [首次启动与本机重置](../../../pkg/cmd/proxy/server/README.md)

macOS arm64 已验证首次交付、十一处启动中断、交互终端交付中断、拒绝启动、独占和显式重置。六个发布目标构建通过。其他平台仍需实机验证。登录、改密和会话由 T10 接续。

## 验收判据

- [x] 主控状态与 CLI 配置隔离，数据库与主密钥分开。先独占目录并检查身份、数据库、密钥、初始化及运行标记，记录本次运行后才开放管理访问。
- [x] 仅首次全新初始化创建一个 admin，随机密码写入私有 initial-admin-password。交互终端明文一次，后台仅指向文件，日志和审计无明文。
- [x] 在建号、交付及完成标记前后中断，可信则续办，不重复建号、打印或重置。已建号但文件遗失时只允许有记录的显式重置。
- [x] 曾初始化却缺少身份、数据库或必要账号以及记录矛盾时拒绝正常启动，保留受限恢复原因。普通重启保留恢复代次，不抢占原进程。
- [x] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [x] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [01.01 初始化中断](../spec.md#1-首次启动与实例接管)，由 [T33](33-remote-takeover.md) 负责整项验收。
- **协作取证** [02.01 登录与时限](../spec.md#2-用户与权限)，由 [T14](14-authorization-events.md) 负责整项验收。
- **协作取证** [12.04 进程行为](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 2 批。可并行的同批票有 [T08](08-embedded-console.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T10](10-user-sessions.md)

## 规格与决策来源

- 规格　[4.2 命令和启动](../spec.md#42-命令和启动) · [4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
