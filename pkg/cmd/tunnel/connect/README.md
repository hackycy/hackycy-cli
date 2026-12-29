# ycy tunnel connect

将原生可信客户端连接到 Tunnel 控制面，并在前台托管本机的 `frpc` 进程。隧道和端口的期望状态在 Server 网页端配置后推送给客户端，连接命令本身不接受本地端口参数。

## 用法

```bash
ycy tunnel connect --server http://127.0.0.1:7500 --token "$CLIENT_TOKEN"
ycy tunnel connect
```

- `--server` 也可通过 `YCY_TUNNEL_SERVER` 提供；未写协议时默认补 `https://`，连接使用默认明文 HTTP 监听的 Server 时必须显式写 `http://`。只接受 origin（协议、主机、端口），不能带路径、查询或凭据。
- `--token` 也可通过 `YCY_TUNNEL_TOKEN` 或 `YCY_TUNNEL_TOKEN_FILE` 提供。
- 两个参数都可以省略：从已记住的连接中选择。只有一个候选时直接使用；有多个候选时在终端中选择，空白、`q`、`quit` 或 `cancel` 取消并正常退出，不启动客户端。
- `--server` 或 `--token` 只提供其一时，会尝试从已记住的连接中补齐需要的信息。

运行 `ycy tunnel connect --help` 查看全部参数。

## 行为与限制

- 前台运行，没有守护进程或服务模式。Ctrl-C（SIGINT）或 SIGTERM 会关闭控制连接、停止本机 `frpc` 并释放该实例的锁。
- 连接在认证成功后才会被记住，且仅当通过 `--token` 提供令牌或该连接已被记住时保存；仅通过环境变量提供的新连接不会自动加入。保存到 `~/.hackycy/cli/config.json`，令牌加密存储，最多保留 32 条，可用 [`ycy config tunnel`](../../config/tunnel/README.md) 查看和删除。
- 非交互环境无法在多个匹配的已记住连接中选择，必须同时提供 `--server` 和 `--token`。
- 客户端实例 ID 由 Server 地址、Token 和本机密钥派生，不能手动编辑。实例状态保存在平台状态目录的 `ycy/tunnel/client/<id>` 下（包括生成的 `frpc.toml` 和最近应用结果）。
- 托管的 FRP 固定为 0.70.1，只支持已发布的 macOS、Linux、Windows amd64/arm64 构建。运行时缺失时会下载并校验，因此首次使用需要可写的状态目录和下载访问。
- 认证失败、控制协议不兼容或 FRP 构建不兼容会直接报错，不会进入重连循环；网络传输故障会退避重连；授权被撤销时客户端停止。
- 同一实例已有另一个前台进程持有时无法启动。

## 相关命令

- [ycy tunnel](../README.md)
- [ycy config tunnel](../../config/tunnel/README.md)
- [根 README 命令索引](../../../../README.md#命令)
