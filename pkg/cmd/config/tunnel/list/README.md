# ycy config tunnel list

列出本机记住的 Tunnel 连接。

## 用法

```bash
ycy config tunnel list
```

输出连接 ID、Server 地址和最后认证时间，按最后认证时间从新到旧排序。Client Token 不会显示。没有记录时输出 `No remembered Tunnel connections configured.`。

## 行为与限制

- 读取时会解密并校验每条连接；ID、Server 地址或 Token 无法解密或校验不通过的记录会被静默跳过。
- 需要与配置配对的主密钥；密钥缺失或不匹配时报错。连接最多保留 32 条，由 [`ycy tunnel connect`](../../../tunnel/connect/README.md) 在认证成功后写入。
- 只读操作，可在非交互环境运行。

## 相关命令

- [ycy config tunnel](../README.md)
- [ycy tunnel connect](../../../tunnel/connect/README.md)
- [配置与备份](../../../../../internal/appconfig/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
