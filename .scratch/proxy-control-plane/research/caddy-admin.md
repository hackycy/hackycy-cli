# Caddy 接管、漂移与回滚的证据边界

**整份配置要防止并发覆盖，可用根路径的 ETag 条件写回 `/config/`。一次加载成功只确认进程接受了配置。** 路由可用、证书就绪和重启恢复各需独立证据。

复核本地 `research/ycy-proxy-caddy` 的 `84cb02b`（`.scratch/proxy-control-plane/research/caddy.md`），沿用 [Caddy v2.11.9](https://github.com/caddyserver/caddy/releases/tag/v2.11.9) 的单进程、本机管理 API、HTTP(S) 反代范围。以下区分官网约定、该版源码及据此给 Agent 的建议。未运行实例或故障注入，其他版本和插件组合需另验。

## 首次接管能读到什么

- [`GET /config/`](https://caddyserver.com/docs/api#get-configpath) 导出当前[原始配置树](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L1213-L1232)的 [JSON 编码](https://github.com/caddyserver/caddy/blob/v2.11.9/admin.go#L1301-L1307)。[根值可为 `null`](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L1213-L1220)，[实例仍可按空配置运行](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L494-L496)。这只能描述当时的配置，不能证明允许接管、磁盘无站点或进程身份正确。读取失败、身份不明、无基线都应标为待核实。
- [`POST /adapt`](https://caddyserver.com/docs/api#post-adapt) 只把输入转为 JSON，须安装对应[适配器，结果可能含警告](https://caddyserver.com/docs/config-adapters#using-config-adapters)。Caddyfile [展开环境变量](https://github.com/caddyserver/caddy/blob/v2.11.9/caddyconfig/caddyfile/parse.go#L60-L98)、[展开导入](https://caddyserver.com/docs/caddyfile/directives/import)、[丢弃注释](https://github.com/caddyserver/caddy/blob/v2.11.9/caddyconfig/caddyfile/lexer.go#L285-L293)。无法从读回值无损还原原文件、变量和导入结构。接管前另存源文件与依赖，列出表单无法表示的字段，避免静默丢弃。
- [内联 PEM 私钥](https://github.com/caddyserver/caddy/blob/v2.11.9/modules/caddytls/pemloader.go#L60-L78)可能随 JSON 读出，应限制[管理端访问](https://caddyserver.com/docs/api#api)并避免在审计中记录明文。[引用文件](https://github.com/caddyserver/caddy/blob/v2.11.9/modules/caddytls/fileloader.go#L61-L90)只提供路径，[自动签发的密钥](https://caddyserver.com/docs/automatic-https#storage)另存于证书存储。仅备份 JSON 无法恢复这些外部材料。

## 如何检测漂移并避免覆盖

1. **按环境建立基线。** 建议记录实例、已确认版本、根 JSON、ETag 和读取时间。比较解析后的 JSON，保留数组顺序，排除[重新编码](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L205-L223)造成的文本差异。排除过期观测和在途变更后，新读回与该实例的已确认值不同，可证明运行配置偏离基线。差异本身无法指认修改者。新期望尚未下发时，应以已确认值判断主机有无漂移。
2. **分开看磁盘与运行行为。** 文件内容变动只证明文件有变化。核查 [`--watch`](https://caddyserver.com/docs/command-line#caddy-run)、[手动 reload](https://github.com/caddyserver/caddy/blob/v2.11.9/cmd/commandfuncs.go#L386-L407) 和[动态配置加载器](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L610-L653)等其他写入来源。[自动插入重定向](https://github.com/caddyserver/caddy/blob/v2.11.9/modules/caddyhttp/autohttps.go#L457-L503)发生在[另行解码](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L329-L344)的运行对象中，证书续期也可独立发生。两者本身都不能证明 JSON 被改写。
3. **用同一范围的条件写入。** 对原生 JSON 对象，取根 ETag 原样放入 `If-Match`，用 `Content-Type: application/json` [`POST /config/` 整体替换](https://github.com/caddyserver/caddy/blob/v2.11.9/admin.go#L1308-L1323)。[处理器传入条件](https://github.com/caddyserver/caddy/blob/v2.11.9/admin.go#L1078-L1115)，在[同一把写锁下先核对再修改](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L168-L208)。摘要不符返回 412，应重读并重新判断冲突。子树 ETag 只核对该范围。[官方标记此机制为实验性](https://caddyserver.com/docs/api#concurrent-config-changes)，多请求无事务。[路径与内容摘要](https://github.com/caddyserver/caddy/blob/v2.11.9/admin.go#L1031-L1039)无法识别改后又改回，也不能阻止后续无条件写入。
4. **区分两个入口。** [`POST /load`](https://caddyserver.com/docs/api#post-load) 可用 `application/json` 整体替换，阻塞至成功或失败，同内容默认跳过。该版[调用 Load](https://github.com/caddyserver/caddy/blob/v2.11.9/caddyconfig/load.go#L96-L121) 时[传入空条件](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L136-L141)，先 GET 再向 `/load` 附加 `If-Match` 仍有覆盖风险。

## 单环境故障与恢复

| 观察 | Caddy 的边界与 Agent 可核验的证据 |
| --- | --- |
| 校验通过、加载被拒 | [校验](https://caddyserver.com/docs/command-line#caddy-validate)不启动应用，[绑定端口](https://github.com/caddyserver/caddy/blob/v2.11.9/modules/caddyhttp/app.go#L564-L582)仍可失败。新应用[启动成功才切换并停止旧应用](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L362-L375)，同步加载失败会[还原旧配置树](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L245-L275)。核验旧路由与读回值。[重载默认关闭已有 WebSocket](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#streaming)。 |
| 管理端变化 | [先替换管理端再初始化应用](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L564-L581)，新端点启动或被禁用后[旧端点异步关闭](https://github.com/caddyserver/caddy/blob/v2.11.9/admin.go#L376-L425)。随后加载失败也可能失联。建议固定管理配置，独立核对管理端与流量。 |
| 超时或回执丢失 | [请求体读完后调用加载](https://github.com/caddyserver/caddy/blob/v2.11.9/caddyconfig/load.go#L87-L121)未传递客户端取消信号。结果暂记未知，重读同一实例，核对目标、旧版或第三种状态。首次读到旧版仍需排除迟到写入，避免盲目重试或回滚。 |
| 加载后上游或 TLS 异常 | [上游计数](https://caddyserver.com/docs/api#get-reverse-proxyupstreams)需结合健康策略。[证书默认后台签发和重试](https://caddyserver.com/docs/automatic-https#errors)，[Caddy 调用 ManageAsync](https://github.com/caddyserver/caddy/blob/v2.11.9/modules/caddytls/tls.go#L626-L637)，[异步错误记日志](https://github.com/caddyserver/certmagic/blob/v0.25.6/config.go#L463-L483)（[依赖版本](https://github.com/caddyserver/caddy/blob/v2.11.9/go.mod#L13)）。分别探测真实域名路由、响应目标和 TLS 握手，区分签发中与失败。若决定回滚，须用当前失败版的 ETag 条件重交本环境已验证的旧 JSON，再读回并复测。无旧版、冲突或恢复失败均不能报已恢复。 |
| 保存失败、进程重启 | 推送非 `null` 配置并完成重载后默认写 [`autosave.json`](https://github.com/caddyserver/caddy/blob/v2.11.9/storage.go#L156-L160)。[`admin.config.persist=false` 跳过写入，建目录或写入失败只记日志](https://github.com/caddyserver/caddy/blob/v2.11.9/caddy.go#L377-L402)。[`--resume` 优先读取此文件](https://github.com/caddyserver/caddy/blob/v2.11.9/cmd/commandfuncs.go#L225-L283)，可能读到旧版，文件缺失走普通启动，其他读取错误或加载失败会导致启动失败。建议另存本环境最后验证版本及依赖，重启后重读并探测。 |

待实测的关键组合包括两个客户端竞争根写入、回执前断连、改管理地址同时占用业务端口、上游离线与签发延迟，以及保存目录不可写后分别携旧文件、缺失文件和损坏文件重启。
