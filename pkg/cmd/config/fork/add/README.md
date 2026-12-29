# ycy config fork add

交互式添加 git fork 提供方实例，供 [`ycy git fork`](../../../git/fork/README.md) 使用。

## 用法

```bash
ycy config fork add
```

命令需要交互式终端，依次询问：

1. 实例名称（别名，不能包含空白）
2. 主机名（如 `gitlab.company.com`）
3. 提供方类型：GitLab 或 GitHub
4. 协议：HTTPS 或 HTTP（自建、无 TLS）
5. 访问令牌（输入时隐藏）

任何一步取消都不会写入配置。

## 行为与限制

- 所有字段必填；主机名只做非空校验，不规范化也不校验格式。
- 同名实例会被直接覆盖且不提示，原 Token 会被替换。
- Token 加密保存在 `~/.hackycy/cli/config.json`，不会回显。
- 非交互环境会报 `config fork add requires an interactive terminal`；没有通过参数提供字段的方式。

## 相关命令

- [ycy config fork](../README.md)
- [ycy git fork](../../../git/fork/README.md)
- [配置与备份](../../../../../internal/appconfig/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
