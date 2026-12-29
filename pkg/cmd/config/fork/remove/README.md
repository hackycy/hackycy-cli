# ycy config fork remove

交互式删除一个 git fork 提供方实例。

## 用法

```bash
ycy config fork remove
```

命令不接受实例名参数：先在选择列表中选择实例，再确认删除（默认 No）。取消或拒绝时输出 `Cancelled` 并以退出码 0 结束，不修改配置。没有配置任何实例时输出 `Nothing to remove` 并以退出码 0 结束。

## 行为与限制

- 需要交互式终端；有实例且处于非交互环境时，报 `config fork remove requires an interactive terminal`。
- 只删除本地的提供方实例配置。
- 没有 `--force` 或其他非交互删除方式。

## 相关命令

- [ycy config fork](../README.md)
- [ycy config fork add](../add/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
