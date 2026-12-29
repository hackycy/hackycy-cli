# ycy config fork

管理 git fork 提供方实例，供 [`ycy git fork`](../../git/fork/README.md) 下载仓库时使用。配置保存在 `~/.hackycy/cli/config.json`，凭据加密与备份见[配置与备份](../../../../internal/appconfig/README.md)。

## 用法

```bash
ycy config fork <子命令> [参数]
```

运行 `ycy config fork --help` 查看全部子命令与全局参数。不带子命令时打印帮助并以退出码 1 结束。

## 子命令

| 子命令 | 说明 |
| --- | --- |
| [`add`](add/README.md) | 添加提供方实例 |
| [`list`](list/README.md) | 列出已配置的提供方实例 |
| [`remove`](remove/README.md) | 删除提供方实例 |

## 相关命令

- [ycy config](../README.md)
- [ycy git fork](../../git/fork/README.md)
- [根 README 命令索引](../../../../README.md#命令)
