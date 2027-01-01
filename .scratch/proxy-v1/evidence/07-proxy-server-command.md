# T07 · proxy 命令组与主控前台运行

在 macOS arm64、Go 1.27.5 上使用临时目录和关闭 CGO 的独立 ycy 二进制执行。[测试记录](07-proxy-server-command.txt)中临时目录名已省略，端口、进程号、ETag 和耗时会随复测变化。证书装载、目录权限、入口和限制见[命令文档](../../../pkg/cmd/proxy/server/README.md)。

## 复现

```sh
make check build cross-build
make command-surface
go test -race -count=1 ./pkg/cmd/proxy/...
YCY_LOG_LEVEL=error YCY_CADDY_BIN=/absolute/path/to/caddy CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestProxyServer' ./acceptance
```

使用[与 T01 相同的下载和校验流程](01-caddy-conditional-write.md#复现)取得 Caddy v2.11.9。未指定 `YCY_CADDY_BIN` 时跳过独立 Caddy 验收。设置父进程日志等级为 error，子进程单独设置日志环境以核对 JSON 和静默输出。运行 `make check` 时使用干净副本，避免架构扫描计入工作目录下另一个原型工作树。

## 观察结果

| 边界 | 操作和结果 |
| --- | --- |
| 12.01 命令与工程 | [命令快照](../../../acceptance/testdata/command-surface/help/ycy__proxy__server.txt)增加组和 server。直接执行组打印帮助并以 1 退出，显式帮助以 0 退出。全路径诊断冲突在启动前拒绝。包清单、Go 和 Web 检查通过，六个发布目标构建成功 |
| 01.01、12.04 前台进程 | [独立程序](../../../acceptance/proxy_server_test.go)在本机 Caddy 不可达时以回环随机端口运行，Agent 默认关闭。第二进程被拒后原入口仍返回 200。SIGINT 后原端口可绑定，原目录和端口可重启，此时 Caddy 还未创建指定的私有管理套接字。JSON 日志仅记录启动、关闭等安全信息。带用户信息的管理地址被拒绝，未回显测试标记 |
| 02.01 传输 | 非回环缺证书或私钥损坏时退出码 1。提供临时证书后客户端校验证书并通过 HTTPS 取得 200，同端口拒绝明文访问。[命令测试](../../../pkg/cmd/proxy/server/tls_unix_test.go)还覆盖过期、错误密钥用途和私钥权限过宽。将证书或 CA 文件换成[命名管道](../../../acceptance/proxy_server_unix_test.go)后，进程拒绝启动且同一状态目录可再次使用 |
| 独立 Agent 入口 | 显式指定监听但缺材料或端口被占用时拒启。临时专用 CA 签发的客户端可经 mTLS 到达独立入口，访问管理页面得到 404。无证书、其他 CA 签发的证书均未进入 HTTP。退出后端口可重新绑定 |
| 12.04 启动失败 | [同进程测试](../../../pkg/cmd/proxy/server/run_test.go)依次制造实例路径不可用、端口冲突和启动输出失败。连续两次呈现失败后可重绑，未记录启动成功。使用符号链接和 `..` 指向同一状态目录仍无法重复持锁。对权限为 `0700` 的实例目录通过 [macOS 沙盒](../../../acceptance/proxy_server_darwin_test.go)单独禁止写入，启动也被拒绝。已有 Unix Socket 须为私有套接字且有私有父目录 |
| 12.04 Caddy 独立运行 | 在隔离目录运行真实 Caddy，通过私有管理套接字读取根配置，对 ycy 发送 SIGTERM。退出前后转发均返回 200 和 V10，根配置和 ETag 一致。记录末尾的 Caddy 终止来自测试夹具清理 |

本票只验证前台进程和监听边界。管理台由 T08 接入，初始账号由 T09 实现，专用 CA 初始化与登记由 T15 实现。[Windows 专项测试](../../../acceptance/proxy_server_windows_test.go)覆盖宽松目录和私钥 DACL、跨进程互斥和强制退出后的重启，在 amd64、arm64 上仅完成交叉编译。未验证其他系统的原生运行、Windows ACL、用户登录或 Agent 业务权限。01.01、02.01、12.01 和 12.04 的完整验收留给各责任票。
