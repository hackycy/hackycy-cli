# ycy config cm set

设置 CM 配置档的一个可选值。

## 用法

```bash
ycy config cm set work model gpt-4.1-mini
ycy config cm set work baseURL https://api.example.com/v1
ycy config cm set work temperature 0.5
ycy config cm set work timeoutMs 60000
```

可设置的键（区分大小写）：

| 键 | 取值 |
| --- | --- |
| `baseURL` | 非空字符串，保存时去掉末尾 `/`，不校验 URL 格式 |
| `model` | 非空字符串 |
| `apiKey` | 任意字符串（包括空值），加密保存 |
| `temperature` | 0 到 2 之间的数字 |
| `timeoutMs` | 不小于 1000 的整数 |
| `maxOutputTokens` | 不小于 32 的整数 |

## 行为与限制

- 配置档不存在或键不受支持时报错退出；命令可在非交互环境使用，不显示被设置的值。
- 未设置的 `temperature`、`timeoutMs`、`maxOutputTokens` 使用默认值 0.2、300000 和 1000。
- 不能通过此命令修改配置档名称或默认配置档（默认配置档用 `ycy config cm use`）。值以 `-` 开头时需在参数前加 `--`。
- 数字解析较宽松：`timeoutMs` 和 `maxOutputTokens` 只取整数前缀（如 `1000suffix` 按 1000 处理）；`temperature` 接受 `0x`、`0b`、`0o` 前缀，空值按 0 处理。

## 相关命令

- [ycy config cm](../README.md)
- [ycy config cm add](../add/README.md)
- [ycy config cm test](../test/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
