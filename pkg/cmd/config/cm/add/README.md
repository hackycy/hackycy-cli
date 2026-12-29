# ycy config cm add

交互式添加 CM（提交信息生成）配置档，供 [`ycy git cm`](../../../git/cm/README.md) 使用。

## 用法

```bash
ycy config cm add
```

命令需要交互式终端，依次询问：

1. 配置档名称（不能包含空白）
2. OpenAI 兼容的 base URL（如 `https://api.openai.com/v1`）
3. 模型名称
4. API key（输入时隐藏）

任何一步取消都不会写入配置。

## 行为与限制

- 名称、base URL、模型和 API key 均为必填；前三项只做非空校验，不校验 URL 格式。
- 同名配置档会被直接覆盖且不提示；覆盖会重置该配置档此前通过 `set` 设置的可选值（`temperature`、`timeoutMs`、`maxOutputTokens`）。
- 如果当前没有默认配置档，新建的配置档会成为默认。
- base URL 保存时去掉末尾的 `/`；API key 加密保存在 `~/.hackycy/cli/config.json`，不会回显。
- 非交互环境会报 `config cm add requires an interactive terminal`；没有通过参数提供字段的方式。

## 相关命令

- [ycy config cm](../README.md)
- [ycy git cm](../../../git/cm/README.md)
- [配置与备份](../../../../../internal/appconfig/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
