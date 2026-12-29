# ycy config cm list

列出已配置的 CM 配置档。

## 用法

```bash
ycy config cm list
```

输出包含配置档名称、模型和 base URL 的表格，默认配置档以 `*` 标记。没有配置档时提示使用 `ycy config cm add` 添加。

## 行为与限制

- 只读取配置摘要，不解密 API key；API key 不会显示。
- 按存储顺序输出，不排序。
- 配置损坏或无法读取时报错退出。非交互环境可正常运行。

## 相关命令

- [ycy config cm](../README.md)
- [ycy config cm add](../add/README.md)
- [配置与备份](../../../../../internal/appconfig/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
