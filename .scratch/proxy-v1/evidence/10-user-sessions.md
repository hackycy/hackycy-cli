# T10 · 浏览器与脚本登录、强制改密和退出

[专项记录](10-user-sessions.txt)列出本次 macOS arm64、Go 1.27.5 和 Chrome 的版本、时间及主要结果。操作方法见[主控说明](../../../pkg/cmd/proxy/server/README.md)，接口见[OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml)。

## 复现

使用隔离的主目录、临时主控状态和随机回环端口。在干净副本的物理路径下执行，避免架构扫描计入嵌套原型工作树，确保 Go 编译覆盖路径与真实目录一致。

```sh
CGO_ENABLED=0 go test -count=1 -v ./internal/proxyapi
go test -race -count=1 ./internal/proxyapi ./pkg/cmd/proxy/...
CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestProxySession|^TestBrowserAcceptanceLoadsRealServices$/^proxy$' ./acceptance ./acceptance/web
GOMAXPROCS=2 GOFLAGS=-p=1 make check
make build cross-build command-surface
make acceptance-web
YCY_CADDY_BIN=/absolute/path/to/caddy make acceptance
```

## 协作取证

| 判例 | 操作和实测 |
| --- | --- |
| 02.01、12.02 浏览器 | [组装后的 ycy 和 Chrome](../../../acceptance/web/proxy_test.go)从深链打开管理台。初始化、登录、改密、重登、查询身份、报告活动、退出当前及全部会话均收到成功响应。强制改密和正常登录后分别刷新，保持地址并按主控结果恢复。390 × 760 视口检查登录、改密和身份页无横向溢出 |
| 02.01 来源与凭据 | [真实存储和 HTTP 处理器](../../../internal/proxyapi/session_test.go)核对 HTTP、HTTPS Cookie 属性，拒绝无来源初始化、缺少或跨会话的 CSRF 头、登录前令牌以及把 Cookie 用作 Bearer。登录后轮换 Cookie 和令牌，改密后清除 Cookie。脚本无 Cookie，无浏览器及事件流依赖。[契约校验](../../../internal/proxyapi/contract_test.go)解析实际调用对应的请求及响应 JSON Schema |
| 01.01、02.01 失效边界 | 初始和本机重置临时密码只能改密或退出，受限查询与报告活动返回 403。改密使其他入口的会话和旧密码失效。改密校验期间到期返回 401，密码未变。受控时钟核对空闲 2 小时和累计 24 小时前 1 纳秒、到点和之后 1 纳秒。读身份不续期，逐小时显式报告活动也不能超过累计上限 |
| 01.01 中断与清理 | [独立脚本](../../../acceptance/proxy_sessions_test.go)运行组装后的 ycy。注入登录与改密审计拒写，均为 503，未交付会话，旧文件和密码仍有效。恢复后以目录占住密码文件路径，改密成功并报告清理待办。旧密码和两个会话立即失效。恢复文件并强制结束主控，重启清理旧文件，已签发的新会话仍可查询原管理员 |
| 02.01 退出与留痕 | 按请求 ID 查登录成功与失败、改密、退出，核对四条撤销记录，未见正常查询和活动的逐条审计。拒写退出审计时返回 503，被阻断会话不可用，另一个会话继续有效。恢复写入并强制重启后按原请求 ID 查到退出结果。检查数据库与诊断输出未发现测试密码及抽查的会话值 |
| 02.02、02.04 本票边界 | 本票核对首位总控的稳定 ID、用户名、总控权限、时限、聚焦重查及失效后访问。环境角色、最后管理员和双订阅的完整判例由 T11 至 T14 后续覆盖 |

## 回归及限制

初次全量检查与降低并行度后的一次复跑均在已有 rm 空目标 PTY 判例看到短暂的选择提示。单包复跑与串行完整检查通过，未修改 rm。首次全量验收通过 macOS 的 /tmp 别名运行，三个缺页覆盖测试未命中编译路径，改在 /private/tmp 物理路径下专项复测与使用 Caddy v2.11.9 的完整验收均通过。

六个发布目标均完成构建。运行结论仅限本机，Linux amd64 完整浏览器验收由 T106 汇总。没有环境、实例、绑定、Agent 或执行任务，无实例执行方记录。审计和本机记录同时不可写时的重启核权、通知重连及真实断电不在本次实测范围。
