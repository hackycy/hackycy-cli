# T08 · 独立内嵌管理台与同源访问

在 macOS arm64 上运行关闭 CGO 的独立 ycy 和 Chrome 159.0.8154.113。[自动化记录](08-embedded-console.txt)包含时间、版本、专项结果和完整检查摘录，省略工作区路径和 pnpm 本机配置警告。[主控文档](../../../pkg/cmd/proxy/server/README.md)说明入口与当前可用范围。

## 复现

在装好依赖的干净副本中执行。开发目录的 `.tmp/proxy-console` 是另一份工作树，直接运行架构扫描会将它的源文件一起计入。

```sh
make check build acceptance-web
pnpm --dir web exec vitest run --reporter=verbose asset-graph.test.ts development-proxy.test.ts
CGO_ENABLED=0 go test -count=1 -v -run 'RouteMatrix|^TestManagement' ./web ./pkg/cmd/proxy/server
CGO_ENABLED=0 go test -count=1 -v -tags=acceptance -run '^TestProxyServer(RequiresEveryEmbeddedShell|Foreground|HTTPS|AgentMTLS)$|^TestBrowserAcceptanceLoadsRealServices$/^proxy$' ./acceptance ./acceptance/web
```

## 观察结果

| 范围 | 操作与实测 |
| --- | --- |
| 12.01 构建与路由 | 完整检查通过。54 个 Vitest 用例通过，Vite 校验三个入口、424 个可达资源，移除动态依赖会失败。普通和验收包清单、依赖检查通过。三套[路由矩阵](../../../web/route_matrix_test.go)通过，管理台的 GET 和 HEAD 带页面安全头与 no-store，引用的 JS、CSS 类型正确且长期 immutable。未知路径和缺失资源为 404，页面错误方法为 405。静态检查没有用户操作或订阅 |
| 12.01 协议与开发转发 | [主控处理器](../../../pkg/cmd/proxy/server/handler_test.go)保留协议错误、Allow 头和流式响应。[Vite 实测](../../../web/development-proxy.test.ts)连接本机 HTTP 测试服务，保留浏览器 Host、Origin、Cookie、CSRF 头和 Set-Cookie。跨站和缺令牌响应保持 403。两条订阅在连接关闭前读到首条事件。关停后端后收到 502，输出中没有查询标记 |
| 12.02 浏览器 | Chrome 运行组装后的 diff、fs 和 proxy server。主控子进程 PATH 只指向临时工作目录。[入口和深链](../../../acceptance/web/proxy_test.go)均加载独立 React 页面。刷新保留环境和 Host 路径，点击检查会话实际请求同源 /api/v1/me，收到未注册接口的 JSON 404，页面提示服务暂不可用。另用 Chrome 在 390 × 760 深色窄屏和 1120 × 700 浅色桌面下实测 Vite 与生产页面，行为一致，开发热更新连接返回 101 |
| 12.04 启动与中断 | [逐一移除页面](../../../acceptance/proxy_console_test.go)用 Go overlay 构建，缺 diff、fs 或 proxy 时均以 1 退出并指出缺页，未创建状态目录。[前台进程](../../../acceptance/proxy_server_test.go)拒绝重复持锁，原进程仍能提供页面、协议和拒绝响应。SIGINT 后可复用端口和目录，重新验证相同结果。输出与 JSON 日志未出现测试标记。HTTPS 和独立 Agent mTLS 入口隔离检查通过 |

评审后补测 diff 开发模式的 `GET` 和 `HEAD /proxy/deep/link`，均保留原 diff 页面。复跑 `make check build acceptance-web` 通过。另运行 `go test -race -count=1 ./pkg/cmd/proxy/... ./web` 通过。

本票验证页面加载和协议传输。主控尚未注册业务端点，测试中的 env_A 和 h-42 只用于路径匹配，没有创建环境或配置。会话、令牌绑定与登录由 T10 提供，实际双订阅由 T14 提供。Agent 命令、其他平台进程和 Linux amd64 的完整浏览器验收留给 T105、T106 等后续票。
