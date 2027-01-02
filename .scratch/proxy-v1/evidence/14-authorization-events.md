# T14 · 双订阅、权限刷新与迟到响应隔离

[专项记录](14-authorization-events.txt)保留平台、时间、环境与用户 ID、审计结果和自动化结果。使用[主控说明](../../../pkg/cmd/proxy/server/README.md)及 [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml)复核同一主控的两种入口。

## 复现

在干净工作副本准备 Web 依赖和 Chrome；本票无需 Caddy。请使用独立工作目录，避免嵌套在其他项目内或复制含有 Go 源码的 `.tmp` 目录。macOS 上使用物理路径执行验收。`make check` 的 ZIP 终端测试会检查输出中是否含有 `/private/`，请在该路径之外运行。

```sh
cd "$(pwd -P)"
pnpm --dir web run lint
pnpm --dir web run typecheck
pnpm --dir web run test
pnpm --dir web run build
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go vet ./...
GOMAXPROCS=2 GOFLAGS=-p=1 GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -count=1 ./...
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -count=1 -v -run '^TestEventStream' ./internal/proxyapi
GOTOOLCHAIN=go1.27.5 GOWORK=off go test -race -count=1 -run '^TestEventStream' ./internal/proxyapi
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestProxyEventStreams$' ./acceptance
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestBrowserProxyEvents' ./acceptance/web
GOTOOLCHAIN=go1.27.5 GOWORK=off CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestBrowserProxyMembers$' ./acceptance/web
```

## 证据与判定

| 范围 | 实测 |
| --- | --- |
| 全局与环境事件契约 | [HTTP 契约与真实存储测试](../../../internal/proxyapi/events_test.go)核对 `GET /me/events` 和 `GET /environments/{envId}/events` 的 `text/event-stream` 响应、`id`/`event`/`data` 分帧和 `no-store` 缓存头；[OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml)定义两种路径和 `Event` 结构，契约用例逐字段校验全局及环境事件。事件数据仅含事件 ID、类型及准许披露的 `environmentId`、`relatedId`，不含用户名、环境名称、请求体或会话值；撤销不可见环境时全局事件省略该环境 ID。未登录 401、未改密 403、不可见环境 404、跨站 403、错误方法 405 均返回 JSON 问题响应；浏览器同源 Cookie 与 Bearer 会话均可订阅，`members` 事件仅发给本环境管理员和总控管理员，只读和配置编辑者不收到成员事件，其他环境订阅不收到无关事件，无变化不产生事件 |
| 释放、撤权与停服 | 会话过期、退出、改密、强制下线或账号禁用时全局流收到 `session` 事件并结束（环境流直接结束），尚未送达的排队通知被丢弃；撤权只终止对应环境的订阅，其他环境订阅和查询继续可用。服务关闭时全部活动订阅即刻结束。[真实进程脚本](../../../acceptance/proxy_events_test.go)与[HTTP 测试](../../../internal/proxyapi/events_test.go)分别核对强制下线、降权、撤销成员、退出、禁用、改密及中断退出后的流结束和后续 401/404 |
| 丢失、重复、迟到与断线 | [浏览器状态层单元测试](../../../web/proxy/live.test.ts)覆盖事件解析、按事件 ID 去重、环境范围过滤、关闭后忽略迟到回调、断线与重连回调。[真实浏览器模拟](../../../acceptance/web/proxy_events_test.go)注入可控事件源，重复发送同一事件 ID 只触发一次环境读取且零次提交；丢弃通知后重新聚焦重新查询并显示无权限；延迟通知按当前权限重查；断线时显示暂停提示并禁用保存和输入，恢复在线后重查并解除暂停；重连重查看到乙环境新名称；失去环境后关闭对应事件源，迟到事件不泄露已隐藏环境信息，不要求事件重放或重复提交 |
| 降权、失权与迟到响应隔离 | [真实浏览器与真实事件流](../../../acceptance/web/proxy_events_test.go)核对降为配置编辑者时成员移除确认框和成员管理控件立即移除，页面不再读取成员接口；持有旧的甲环境管理员读取响应，降为只读后释放响应，页面仍显示无权限；撤销甲环境角色后页面清空为统一提示，不再请求甲的接口，目录不再列出甲；另一标签页的乙环境保持可用并随改名实时更新。服务端每次读取和写入重新核权，旧权限请求不能写回或读回数据 |
| 时限与独立轮询 | [可注入时钟测试](../../../internal/proxyapi/events_test.go)核对订阅、轮询和重连不更新活动时间：空闲到期前仍有效、恰好到点失效，累计 24 小时不可延长，过期订阅收到 `session` 事件或结束，不再返回数据。[真实进程脚本](../../../acceptance/proxy_events_test.go)对同一用户反复轮询、重连和订阅后核对数据库 `sessions.active` 未变化。脚本仅用 Bearer 会话和普通 HTTP 查询（不依赖 SSE）也可轮询同一权限和状态结果；同源浏览器校验与 Bearer 行为一致 |
| 双入口、契约与脚本查询 | [浏览器验收](../../../acceptance/web/proxy_events_test.go)与[独立进程验收](../../../acceptance/proxy_events_test.go)按同一权限集核对管理台显示、直接 API 返回和审计结果一致。脚本使用短期 Bearer 会话订阅或直接查询环境角色、成员、404/401，不依赖浏览器或 SSE。相关端点、事件结构和拒绝响应已补齐 OpenAPI 3.1 并在[主控说明](../../../pkg/cmd/proxy/server/README.md)说明 |
| 审计、脱敏与中断 | 成功订阅不逐次记审计，拒绝按全局或环境归属记录固定原因和结果；[HTTP 测试](../../../internal/proxyapi/events_test.go)在审计写入处注入失败，核对成员变更返回 503 且不发出事件，恢复后同请求键只提交并通知一次；退出和禁用审计失败时仍不改变权限、流按当前状态结束。按 §4.19 核对审计与数据库/日志不含密码、会话值、请求键或用户输入明文；需要留痕的变更与审计共同提交，审计失败时不报告成功也不通知 |

## 适用范围

本次在 macOS arm64 的临时目录和随机回环端口执行。事件流、权限刷新、迟到响应隔离、时限及审计中断在真实主控进程、真实 SQLite 存储、真实 Chrome 事件源和模拟断线/重复/丢失/迟到通知下核对。环境仅为本机未绑定逻辑环境，不涉及 Caddy 接管、Agent、Host 配置或跨平台浏览器整体验收；跨平台浏览器整体验收由 T106 汇总。
