# T13 · 环境成员及三种环境角色

[专项记录](13-environment-roles.txt)保留平台、时间、请求与环境 ID、审计关联和自动化结果。使用[主控说明](../../../pkg/cmd/proxy/server/README.md)及 [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml)复核同一主控的两种入口。

## 复现

在干净工作副本准备 Web 依赖和 Chrome；本票无需 Caddy。请使用独立工作目录，避免嵌套在其他项目内或复制含有 Go 源码的 `.tmp` 目录。macOS 上使用物理路径执行验收。`make check` 的 ZIP 终端测试会检查输出中是否含有 `/private/`，请在该路径之外运行。

```sh
cd "$(pwd -P)"
make check-web
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go vet ./...
GOMAXPROCS=2 GOFLAGS=-p=1 GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -count=1 ./...
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -count=1 -v -run '^Test(Member|EnvironmentCreationWithAdministrators|EnvironmentCreationAdministratorAudit|EditorRoleCannotManageMembers|InterruptedMemberResponseReplays)' ./internal/proxyapi
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -count=1 -v -run '^TestConcurrentChangesPreserveLastAdministrator$' ./internal/proxyapi
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestProxyMember' ./acceptance
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestBrowserProxyMembers$' ./acceptance/web
GOTOOLCHAIN=go1.27.5 GOWORK=off go test -race -count=1 -run '^Test(Member|EnvironmentCreationWithAdministrators|EnvironmentCreationAdministratorAudit|EditorRoleCannotManageMembers|InterruptedMemberResponseReplays)$' ./internal/proxyapi
```

## 证据与判定

| 范围 | 实测 |
| --- | --- |
| 创建与显式角色 | [HTTP、真实存储和升级](../../../internal/proxyapi/members_test.go)检查创建环境可指定已有用户为初始管理员，创建者本身没有显式角色；未知或重复用户名按 `administrators` 字段返回 422 且不留下环境或部分角色；创建审计按初始管理员逐条记 `set_environment_role` 并关联创建请求。每人每环境只有一条显式角色，列表只返回本环境成员；旧库升级补充审计及请求账本列后成员操作与权限矩阵仍有效 |
| 02.02 角色矩阵与隔离 | [真实进程脚本](../../../acceptance/proxy_members_test.go)构造甲管理员、乙只读、丙不可见的同一用户。列表、环境深链、成员查询和写操作分别按未登录 401、可见无权 403、不可见及不存在 404 返回；[HTTP 契约测试](../../../internal/proxyapi/members_test.go)另核对畸形请求体、无效角色和未知用户名校验都在授权之后，只读和配置编辑者不能查看或变更成员，环境管理员不能修改总控身份及环境设置，可见拒绝记本环境审计而不可见拒绝只记全局审计且不泄露目标信息 |
| 即时生效与最后显式管理员 | 角色授予、变更和撤销立即反映到下一请求，原会话保持有效，其他环境的角色互不影响。另一显式管理员存在时不提示；撤销或降级最后一位显式环境管理员成功并在 API 响应和页面提示总控管理员仍负责管理，总控管理员继续管理该环境。无变化返回 `changed:false` |
| 总控降级、同名重建与并发保护 | [HTTP、真实存储和验收脚本](../../../internal/proxyapi/members_test.go)核对升为总控后继承全部环境但不改写显式角色，降级立即撤销既有会话，重新登录只保留原显式角色，不可见环境与原继承权限不再存在。删除用户撤销显式授权，同名新用户取得新 ID 且不继承角色或历史，审计保留原用户 ID 和当时用户名。另核对总控管理员自身的降级保护及[并发禁用、删除、降级和重置最后可用总控管理员](../../../internal/proxyapi/users_test.go)仍至少保留一位可用管理员 |
| 双入口与脚本查询 | [浏览器管理台和独立脚本](../../../acceptance/web/proxy_members_test.go)从管理台创建环境并指定初始管理员，核对页面与 API 的成员列表、请求 ID 和环境审计记录一致。脚本用会话令牌直接查询列表、成员、深链及写入，不依赖浏览器或 SSE。核对创建、重命名、成员授予/变更/撤销、最后管理员提示、只读和不可见深链均按当前权限返回相同结果，页面不显示超出权限的数据或控件 |
| 审计、重送与中断 | [HTTP 测试](../../../internal/proxyapi/members_test.go)和[独立进程验收](../../../acceptance/proxy_members_test.go)核对审计不可写时成员写入返回 503 且角色、请求账本和环境审计均回滚，恢复后同键只提交一次；拒绝与无变化也留审计但不持久化无效用户名、角色原文、请求键或会话值。丢失响应后重启并重送返回原请求 ID 和原结果；成员请求与同环境改名共用去重范围并拒绝跨动作复用，不同环境可用相同请求键。强制结束主控后核对数据库和日志未出现请求键、密码或输入明文 |
| 管理台布局与权限切换 | 在 390 像素窄屏和普通视口核对成员创建、角色变更、单条撤销及二次确认，刷新深链保留页面；创建表单每行一个用户名，包含逗号的准确用户名同样可从管理台提交。只读成员打开成员深链只看到无权限提示，不可见环境显示统一提示且不出现环境名称，只读工作区不提供成员入口。环境管理员在会话中被降权后继续写入收到 403，页面清除过期成员列表、入口和控件并重新核对权限。撤销成员后脚本确认其会话仍有效但不再可见该环境 |

## 适用范围

本次在 macOS arm64 的临时目录和随机回环端口执行。成员角色变更、总控降级、同名重建、并发最后总控管理员保护和浏览器/脚本双入口均在真实主控进程上核对。环境仅为本机未绑定逻辑环境，未涉及 Caddy 接管、Agent、Host 配置或 SSE 事件订阅；实例绑定、事件通知、Host 表单和完整审计查询分别由 T20、T14、T24 和 T86 接续。跨平台浏览器整体验收由 T106 汇总。
