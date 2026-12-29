# ycy config cm remove

删除一个 CM 配置档。

## 用法

```bash
ycy config cm remove work
```

`<profile>` 必须是完整的配置档名称。命令会要求确认（默认 No）；拒绝或取消时输出 `Cancelled` 并以退出码 0 结束，不修改配置。

## 行为与限制

- 配置档不存在时报 `CM profile not found: <name>` 并以退出码 1 结束。
- 删除默认配置档后，新的默认配置档变为存储顺序中的第一个剩余配置档；没有剩余配置档时清空默认值。
- 需要交互式终端确认，没有 `--force`；非交互环境在确认配置档存在后会报 `config cm remove requires an interactive terminal`。

## 相关命令

- [ycy config cm](../README.md)
- [ycy config cm use](../use/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
