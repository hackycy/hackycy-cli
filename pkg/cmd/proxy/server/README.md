# ycy proxy server

在当前进程中启动主控。默认监听 `127.0.0.1:1206`，无需本机 Caddy。成功时标准输出显示实际绑定地址、管理台入口和 Agent 接入状态。按 Ctrl+C 退出，Unix 上也可发送 SIGTERM。主控只关闭自己的服务，不启动、接管或停止 Caddy。

```bash
ycy proxy server
ycy proxy server -a ::1 -p 0
ycy proxy server --state-dir ./server --instance-dir ./instances
```

本阶段可用 GET 或 HEAD 请求入口 `/` 确认主控运行。管理台页面、用户 API 和 Agent 登记协议尚未提供，未开放匿名管理操作。

## 参数

| 参数 | 行为 |
| --- | --- |
| `-a, --address` | 管理入口的 IP 地址。`localhost` 固定为 `127.0.0.1`。回环使用 HTTP，非回环强制 HTTPS |
| `-p, --port` | 默认 1206，范围 0 到 65535，0 由系统选择空闲端口 |
| `--state-dir` | 主控状态目录，默认在平台状态目录下的 `ycy/proxy/server`。运行期间独占其中的 `.writer.lock`，请保留该文件 |
| `--instance-dir` | 本机实例目录，默认在平台状态目录下的 `ycy/proxy/instances`，独立于主控状态目录 |
| `--caddy-admin` | 默认 `http://127.0.0.1:2019`。仅接受带端口的 HTTP(S) 回环 IP 地址或下述 Unix Socket。启动时不连接管理端 |
| `--agent-listen` | 默认关闭。显式指定 `IP:端口` 后另开独立 mTLS 入口，例如 `127.0.0.1:8443`。IPv6 需加方括号。该入口不提供管理台 |

平台状态目录沿用 fs 的约定。Linux 优先使用 `XDG_STATE_HOME`，否则使用 `~/.local/state`。macOS 使用 `~/Library/Application Support`。Windows 优先使用 `LOCALAPPDATA`，否则使用用户目录下的 `AppData/Local`。

主控创建缺少的目录。Unix 上已有目录须归运行用户所有且权限为 `0700`。Unix Socket 写作 `unix:///绝对路径/admin.sock`，要求直接父目录归运行用户所有且权限为 `0700`。若 Caddy 尚未创建套接字，主控仍可启动。已有套接字须归运行用户所有且仅限本人访问。不接受普通文件或套接字符号链接。Windows 请使用回环地址。

## 证书装载

下列路径相对于 `--state-dir`。运维人员在启动前放置 PEM 文件，更换后重启主控。私钥使用未加密 PEM，Unix 上须归运行用户所有且仅本人可读写，建议权限为 `0600`。Windows 的状态目录、实例目录和私钥文件要求受保护的专用 DACL，仅授权当前用户、SYSTEM 和 Administrators。

| 入口 | 文件与信任 |
| --- | --- |
| 非回环管理入口 | `https/cert.pem` 和 `https/key.pem`。证书链从叶证书开始。默认按系统根验证，私有链须附上自签根，也可使用自签叶证书。访问端需另行信任对应证书 |
| Agent | `agent/cert.pem` 和 `agent/key.pem`，另用 `agent/ca.pem` 提供一张独立自签 CA 证书。服务端和客户端证书均须由该 CA 信任。缺少有效客户端证书时无法访问 |

使用具体 IP 时，证书的主题备用名称（SAN）须包含该 IP。监听 `0.0.0.0` 或 `::` 时，使用证书中首个具体 DNS 名或可用 IP 作为访问地址。请保证该地址能指向主控。缺少所需材料、密钥不匹配、证书过期、用途或名称不符、绑定失败均以非零状态退出。

## 相关命令

- [ycy proxy](../README.md)
