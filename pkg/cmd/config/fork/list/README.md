# ycy config fork list

列出已配置的 git fork 提供方实例。

## 用法

```bash
ycy config fork list
```

输出实例名称、类型、协议、主机和 Token 预览。Token 预览来自加密后密文的前 4 个字符再加 `***`，不是真实 Token 的前缀。没有实例时提示使用 `ycy config fork add` 添加。

## 行为与限制

- 只读取配置摘要，不解密 Token，也不校验本机密钥是否可用。
- 按存储顺序输出，不排序。非交互环境可正常运行。

## 相关命令

- [ycy config fork](../README.md)
- [ycy config fork add](../add/README.md)
- [配置与备份](../../../../../internal/appconfig/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
