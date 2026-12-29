# ycy tunnel server

运行 Tunnel 控制面并托管本机的 `frps` 进程。控制面提供管理网页、API 和客户端控制端点；每个已认领的 Remote Node 各自运行自己的 `frps`。

## 用法

```bash
export YCY_TUNNEL_ADMIN_PASSWORD='replace-with-a-strong-password'
ycy tunnel server --data-dir /var/lib/ycy-tunnel-server
```

每次启动都必须设置 `YCY_TUNNEL_ADMIN_PASSWORD`（5–256 字符），它用于初始化管理员登录。管理员用户名默认为 `admin`，可用 `YCY_TUNNEL_ADMIN_USER` 覆盖。运行 `ycy tunnel server --help` 查看全部参数、默认值和对应环境变量。

浏览器入口默认为 `http://<server-host>:7500`（控制端口）。控制端口、FRP 端口、HTTP 端口和公网端口池都有默认值：三个监听端口互不重复，且都不能落在端口池范围内。

## 行为与限制

- 前台运行，没有守护进程模式。SIGINT/SIGTERM 会关闭监听、停止托管的 FRPS 并释放状态锁。
- 控制面监听明文 HTTP，没有内置 TLS；会话 Cookie 为 `HttpOnly`、`SameSite=Strict`，但不带 `Secure`。默认绑定所有网卡，同时暴露管理网页、API 和客户端控制端点，不要把控制端口直接暴露给不可信网络。
- 控制面先于本机 FRPS 就绪，网页和日志会显示 FRPS 状态。本机 FRPS 启动失败不会让整个 Server 进程退出，应分别确认“网页可访问”和“FRPS 正在运行”。
- 管理页面包含 `/accounts`、`/clients`、`/nodes` 和 `/server`：在 `/nodes` 认领并配置节点，在 `/clients` 管理账户、客户端令牌、客户端与隧道定义。
- 数据目录在首次初始化时必须是私有、非符号链接的空目录；已有状态会在普通重启时重新打开。升级到不兼容版本时必须使用新的空目录，不要指向旧目录，并保留旧目录（含 SQLite WAL/SHM）以便回滚。没有自动迁移或自动备份，升级后需要重建账户、客户端、令牌和隧道。
- `controller.key` 必须与数据库一起保存；丢失后无法通过新建 Controller 或远程重新绑定节点修复。
- 客户端协议版本为 5，托管的 FRP 固定为 0.70.1。部署时 Server、Node 和客户端应使用同一版本的 `ycy` release，不兼容的客户端会被拒绝。
- 节点正常移除与 Force Forget 都不会保证远程 `frps` 已停止；远程节点可能继续使用旧配置服务，直到节点确认禁用。详见[部署说明](../../../../deploy/tunnel-node.md)。

## 相关命令

- [ycy tunnel](../README.md)
- [ycy tunnel node](../node/README.md)
- [ycy tunnel connect](../connect/README.md)
- [Tunnel 部署说明](../../../../deploy/tunnel-node.md)
- [根 README 命令索引](../../../../README.md#命令)
