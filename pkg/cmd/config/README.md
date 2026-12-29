# ycy config

管理 ycy 的本地配置，包括 CM 配置档、Fork 提供方实例和已保存的 Tunnel 连接。这些配置共用 `~/.hackycy/cli/config.json`，存储位置、主密钥与备份见[配置与备份](../../../internal/appconfig/README.md)。

## 用法

```bash
ycy config <子命令> [参数]
```

运行 `ycy config --help` 查看全部子命令与全局参数。不带子命令时打印帮助并以退出码 1 结束。

## 子命令

| 子命令 | 说明 |
| --- | --- |
| [`cm`](cm/README.md) | 管理 CM 配置档 |
| [`fork`](fork/README.md) | 管理 git fork 提供方实例 |
| [`tunnel`](tunnel/README.md) | 管理已保存的 Tunnel 连接 |

## 相关命令

- [根 README 命令索引](../../../README.md#命令)
