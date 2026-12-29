# ycy tunnel node

运行远程 Tunnel Node 的管理监听，并根据 Server 推送的已接受配置托管本机 `frps` 进程。

## 用法

```bash
ycy tunnel node --management-bind-address 0.0.0.0 --management-port 7600 --data-dir /var/lib/ycy-tunnel-node
```

管理默认绑定 `0.0.0.0:7600`，数据目录默认为平台状态根下的 `ycy/tunnel/node`。对应环境变量为 `YCY_TUNNEL_NODE_MANAGEMENT_BIND_ADDRESS`、`YCY_TUNNEL_NODE_MANAGEMENT_PORT` 和 `YCY_TUNNEL_NODE_DATA_DIR`。管理地址必须是 IP 地址，不能是主机名。运行 `ycy tunnel node --help` 查看全部参数与默认值。

首次启动会生成节点 ID 和身份，并打印：

```text
Node fingerprint: SHA256:<...>
Management listener: http://<bound-address>
```

在 Server 网页端（`http://<server-host>:7500/nodes`）录入并预览节点管理地址，比对**完整**指纹后确认认领。第一个有效认领会固定 Controller 绑定，之后不能改绑。

## 行为与限制

- 前台运行。SIGINT/SIGTERM 只停止管理监听，并不等于禁用节点：远程 `frps` 可能继续服务，重启后节点也会恢复上次已接受的运行配置。
- 状态目录保存节点身份、Controller 绑定和最后一次 FRPS 配置。必须保持私有、位于本机文件系统并在重启间保留；不要与其他 Node 共用，也不要把 SQLite WAL/SHM 放在跨主机存储上。丢失该目录会生成新的身份和指纹，相同 IP:端口不能恢复旧节点。
- FRPS 绑定端口、HTTP vhost 端口、公网端口池、对外 FRP 地址和 HTTP 入口地址都在 Server 网页端配置，`ycy tunnel node` 没有这些参数。节点在接受配置后才会准备并启动本机 `frps`。
- 管理端口默认对所有网卡开放，应只允许 Server 访问，不要暴露给公网。`GET /health` 只证明管理进程在响应，不证明 `frps` 正在运行。
- 移除节点需要没有当前或待处理的客户端，Server 会排队禁用并等待节点确认 FRPS 已停止；离线节点可能仍在转发旧流量。Force Forget 只删除 Server 记录，远程 FRPS 可能继续运行，节点也仍绑定原 Controller。
- 要改用新的 Controller，需要停止节点并手动清空整个数据目录；没有远程重置或改绑命令。
- 状态损坏、实例锁被占用、端口被占用或管理协议不兼容时启动失败。

## 相关命令

- [ycy tunnel](../README.md)
- [ycy tunnel server](../server/README.md)
- [Tunnel 部署说明](../../../../deploy/tunnel-node.md)
- [根 README 命令索引](../../../../README.md#命令)
