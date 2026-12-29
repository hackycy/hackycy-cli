# ycy config tunnel

管理本机记住的 Tunnel 连接，供 [`ycy tunnel connect`](../../tunnel/connect/README.md) 复用。配置保存在 `~/.hackycy/cli/config.json`，凭据加密与备份见[配置与备份](../../../../internal/appconfig/README.md)。

## 用法

```bash
ycy config tunnel <子命令> [参数]
```

运行 `ycy config tunnel --help` 查看全部子命令与全局参数。不带子命令时打印帮助并以退出码 1 结束。

## 子命令

| 子命令 | 说明 |
| --- | --- |
| [`list`](list/README.md) | 列出已记住的 Tunnel 连接 |
| [`remove`](remove/README.md) | 删除本机记住的 Tunnel 连接 |

## 相关命令

- [ycy config](../README.md)
- [ycy tunnel connect](../../tunnel/connect/README.md)
- [根 README 命令索引](../../../../README.md#命令)
