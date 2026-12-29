# ycy config cm

管理 CM（提交信息生成）提供方的配置档（profile），供 [`ycy git cm`](../../git/cm/README.md) 生成提交信息时使用。配置保存在 `~/.hackycy/cli/config.json`，凭据加密与备份见[配置与备份](../../../../internal/appconfig/README.md)。

## 用法

```bash
ycy config cm <子命令> [参数]
```

运行 `ycy config cm --help` 查看全部子命令与全局参数。不带子命令时打印帮助并以退出码 1 结束。

## 子命令

| 子命令 | 说明 |
| --- | --- |
| [`add`](add/README.md) | 添加 CM 配置档 |
| [`list`](list/README.md) | 列出已配置的 CM 配置档 |
| [`remove`](remove/README.md) | 删除 CM 配置档 |
| [`set`](set/README.md) | 设置 CM 配置档的可选值 |
| [`test`](test/README.md) | 测试 CM 配置档 |
| [`use`](use/README.md) | 设置默认 CM 配置档 |

## 相关命令

- [ycy config](../README.md)
- [ycy git cm](../../git/cm/README.md)
- [根 README 命令索引](../../../../README.md#命令)
