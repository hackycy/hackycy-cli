# T11 · 用户管理与最后管理员保护

[专项记录](11-user-administration.txt)列出本次执行时间、平台、构建及结果。[主控说明](../../../pkg/cmd/proxy/server/README.md)和 [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml)说明操作方法、字段及错误处理。

## 复现

在干净的工作副本中准备 Web 依赖、Chrome 和 Caddy。不要复制含其他原型源码的 `.tmp` 目录，架构回归会扫描其中的 Go 文件。完成 Web 构建后再执行打包验收。macOS 在物理路径下执行验收，以便既有的缺页测试匹配构建路径。

```sh
GOMAXPROCS=2 GOFLAGS=-p=1 make check
make build cross-build command-surface
CGO_ENABLED=0 go test -count=1 -v ./internal/proxyapi
go test -race -count=1 ./internal/proxyapi ./pkg/cmd/proxy/...
cd "$(pwd -P)"
CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestProxyUser|^TestBrowserAcceptanceLoadsRealServices$/^proxy$' ./acceptance ./acceptance/web
YCY_CADDY_BIN=/absolute/path/to/caddy make acceptance
```

## 协作取证

| 判例 | 实测 |
| --- | --- |
| 02.02、11.03 双入口 | [Chrome 和组装后的 ycy](../../../acceptance/web/proxy_test.go) 在 390 × 760 视口创建用户。独立脚本从列表核对同一用户 ID，用页面交付的临时密码登录、改密，刷新后不再显示密码。页面授予、撤销总控权限。脚本对正在浏览账号列表的总控降级，页面聚焦后回到登录，普通身份重新登录不能读取列表或操作。页面重置、强制下线、禁用、启用、删除，脚本核对会话及登录结果。拒绝最后总控降级并显示原因 |
| 02.02 并发与重启 | [真实存储和 HTTP 处理器](../../../internal/proxyapi/users_test.go) 对已改密的两位总控同时发起各自的禁用、删除、降级或在线重置。每组只有一次成功，另一请求为 409，拒绝原因为 last_administrator。原会话失效，重启后仅余一位可用总控。已授予总控但仍须改密的账号不计入可用人数。全局审计核对拒绝依据 |
| 02.02 会话与权限 | 未登录、凭据失效返回 401。受限会话和普通用户返回 403，先核权再报参数错误。重置后浏览器、脚本及旧密码均失效。角色变化、禁用、删除及强制下线撤销多份会话。无变化的重复授权不退出。按原 ID 重送删除不会删除同名新用户 |
| 07.11 一次性交付 | 同键并发创建只交付一次。创建后重启、重置后重送均返回原请求和账号 ID，重送不再交付密码。控制时钟在去重截止前 1 纳秒、到点、之后 1 纳秒重送均无新交付。改换目标或内容拒绝。无效用户名错误定位到 username。请求和响应按 [OpenAPI 契约校验](../../../internal/proxyapi/contract_test.go) |
| 11.03 授权归属 | [打包脚本验收](../../../acceptance/proxy_users_test.go) 在隔离状态中预置甲乙两个环境和甲的只读授权。阻断乙的环境审计后，授权返回 503，普通身份和原会话不变。解除故障后重试成功，甲乙各一条本地影响。降级后删除账号，只有甲记录显式授权失效。同名新账号删除时没有继承旧记录。用请求 ID 核对操作人、目标、重送及本人退出与强制下线的独立记录 |
| 07.11、11.03 中断 | 全局审计拒写时创建和重置返回 503，未交付密码，原会话仍可用。禁用时返回 restriction_pending，目标访问立即受阻，总控仍可用。重复请求沿用原 ID，换意图被拒。强制结束主控后独立核对私有记录、请求、来源、用户、操作人、时间与恢复代次。重启后核对永久禁用、补录和本机文件清理。数据库、诊断及独立记录抽查未发现明文密码、会话值或请求键 |

## 适用范围

本次在 macOS arm64、独立临时目录和随机回环端口自动执行。环境与角色由测试夹具预置，创建环境和成员管理入口由 T12、T13 接续。四种身份查阅审计、跨恢复代次和全部期限的整项判例分别由 T86、T97 汇总。本次没有 Caddy 配置变更、Agent 或实例执行尝试，无执行方记录。故障为审计拒写和进程中断，未模拟真实断电。若常规审计及独立记录都不能写入，内存中的阻断可能在重启后丢失，重启核权由 T88 接续。
