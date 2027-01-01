# T12 · 创建环境与总控工作区导航

[专项记录](12-environment-workspace.txt)保留平台、时间、请求与环境 ID、审计关联和自动化结果。使用[主控说明](../../../pkg/cmd/proxy/server/README.md)及 [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml)复核同一主控的两种入口。

## 复现

在干净工作副本准备 Web 依赖、Chrome 和 Caddy。请使用独立工作目录，避免嵌套在其他项目内或复制含有原型 Go 源码的 `.tmp` 目录。macOS 上使用物理路径执行验收。`make check` 的 ZIP 终端测试会检查输出中是否含有 `/private/`，请在该路径之外运行。

```sh
cd "$(pwd -P)"
GOMAXPROCS=2 GOFLAGS=-p=1 make check
make build cross-build command-surface acceptance-web
CGO_ENABLED=0 go test -count=1 -v -run '^TestEnvironment' ./internal/proxyapi
CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestProxyEnvironment' ./acceptance
CGO_ENABLED=0 go test -tags=acceptance -count=4 -v -run '^TestBrowserAcceptanceLoadsRealServices$/^proxy$' ./acceptance/web
go test -race -count=1 ./internal/proxyapi ./pkg/cmd/proxy/...
YCY_CADDY_BIN=/absolute/path/to/caddy make acceptance
```

## 证据与判定

| 范围 | 实测 |
| --- | --- |
| 02.02 权限 | [HTTP 和真实存储](../../../internal/proxyapi/environments_test.go)分别检查未登录 401、须改密 403、无总控身份不能创建、可见只读环境不能改名 403、不可见及不存在 404。先核权再报告字段错误。旧库升级保留环境和只读成员。升为总控后创建第二个环境，另一总控立即拥有管理权限。降级并重新登录仅余原来的显式只读授权 |
| 名称与重送 | 新主控两次启动列表都为空。名称去掉首尾空白，使用 Unicode 大小写折叠查重。并发创建大小写不同的同名环境，仅一笔提交。重命名不改变 ID，另一环境可复用旧名。描述可独立更新。省略描述会清空它，显式传入 `null` 返回 400 并保留原值。跨重启重送保留原结果且不覆盖新描述。在去重期限前 1 纳秒、到点和到点后 1 纳秒，用同一用户的新会话重送，均返回原请求及环境 ID。账号管理和创建环境不能复用同一用户的全局请求键。按[契约测试](../../../internal/proxyapi/contract_test.go)校验请求和响应 |
| 02.04、05.04、05.07、12.02 工作区隔离 | [打包管理台和独立脚本](../../../acceptance/web/proxy_environments_test.go)分别从本机、远端引导创建，远端重名被拒。脚本核对名称、描述、角色和未绑定状态。Chrome 同一会话的两页分别进入 North 和以 South 开头的长名称环境，刷新后比对地址、页头、菜单和窄屏宽度。拦住真实改名前的查询响应，等新名称显示后才释放，旧响应未覆盖新名称。返回总控时核对原环境及目的地，留在原页可继续输入，放弃后脚本确认未保存草稿。另查已获权环境中不存在的 Host 深链和普通用户无权进入的真实环境，均未进入其他环境，仍可返回获权列表 |
| 浏览器草稿与重送 | 在 390 像素浅色和 1366 像素深色窗口中滚动长名称提示，标题、目的地和操作均可见。主控完成 PUT 后丢弃响应，再让聚焦后的环境查询失败。草稿仍在，保存按钮禁用。重连后核对原请求，显示重送回执和已保存描述 |
| 双入口与审计 | 从管理台取得创建和修改回执，用独立脚本读取同一环境 ID。在同一主控核对创建请求、关联的环境审计、修改请求和恢复代次。另用独立请求分别修改名称和描述，核对 `changed_fields` 只记录对应字段名 |
| 审计中断与结果未知 | 使全局审计拒写，创建返回 503，列表为空。恢复后中断 HTTP 回执，重新启动并用相同键核对创建。阻断环境审计，更新和创建均返回 503，旧信息仍可查询。解除故障后重试成功。核对创建与对应环境记录、修改和拒绝依据。业务描述、未通过校验的输入、会话值和请求键不写入审计 |
| 进程中断 | [独立进程验收](../../../acceptance/proxy_environments_test.go)用脚本创建环境，强制结束主控，在原目录重启。重送取得原请求及环境 ID，列表仅一个未绑定环境。重名返回 409。停机核对审计，抽查数据库和进程诊断未出现会话值、请求键明文 |

## 适用范围

本次在 macOS arm64 的临时目录和随机回环端口执行。两种引导都只创建逻辑环境。没有 Caddy 或 Agent 的接管、执行、绑定代次或现场记录，也未模拟物理断电。角色管理、事件订阅、实例检查、Host 表单与审计查询分别由 T13、T14、T20、T24 和 T86 接续。跨环境查环、三种 Host 类型和 Linux amd64 浏览器整体验收由各责任票汇总。
