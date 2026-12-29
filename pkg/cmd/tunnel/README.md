# ycy tunnel

管理可信 Tunnel 客户端与隧道定义。

## 用法

```bash
ycy tunnel <子命令> [参数]
```

运行 `ycy tunnel --help` 查看全部子命令与全局参数。不带子命令时打印帮助并以退出码 1 结束。

## 子命令

| 子命令 | 说明 |
| --- | --- |
| [`connect`](connect/README.md) | 将原生可信客户端连接到 Tunnel 控制面 |
| [`node`](node/README.md) | 运行远程 Tunnel Node 管理监听 |
| [`server`](server/README.md) | 运行 Tunnel 控制面并托管 frps 进程 |

## 相关命令

- [已保存的 Tunnel 连接配置](../config/tunnel/README.md)
- [Tunnel 部署说明](../../../deploy/tunnel-node.md)
- [根 README 命令索引](../../../README.md#命令)
