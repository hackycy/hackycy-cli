# ycy config cm use

将指定 CM 配置档设为默认配置档。

## 用法

```bash
ycy config cm use work
```

## 行为与限制

- 配置档不存在时报 `CM profile not found: <name>` 并以退出码 1 结束。
- 只修改默认配置档，不检查该配置档是否已填写 API key 或可用地址；可在非交互环境使用。
- 成功时输出 `Default CM profile set to <name>`。

## 相关命令

- [ycy config cm](../README.md)
- [ycy config cm list](../list/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
