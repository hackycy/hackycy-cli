# ycy config tunnel remove

删除本机记住的一个 Tunnel 连接。不会删除服务端的 Trusted Client，也不会停止正在运行的客户端。

## 用法

```bash
ycy config tunnel remove
ycy config tunnel remove v1_AbCd...
ycy config tunnel remove v1_AbCd... --force
```

- 不带连接 ID 时在终端列表中选择要删除的连接，然后确认（默认 No）。
- `[connection-id]` 是 `ycy config tunnel list` 显示的 `v1_...` ID，不是 Server 地址。带 ID 时仍会要求确认，除非使用 `-f, --force`。
- 取消或拒绝删除会输出 `Cancelled. No local Tunnel connection was removed.` 并以退出码 0 结束。

## 行为与限制

- 非交互环境必须同时提供连接 ID 和 `--force`，否则报 `config tunnel remove requires a connection ID and --force in a non-interactive environment`。
- 连接不存在时报 `Tunnel connection not found` 并以退出码 1 结束。
- 没有记住任何连接且未指定 ID 时输出 `No remembered Tunnel connections configured. Nothing to remove.` 并以退出码 0 结束。
- 只删除 `~/.hackycy/cli/config.json` 中的本地记录，服务端状态和其他配置不受影响。

## 相关命令

- [ycy config tunnel](../README.md)
- [ycy config tunnel list](../list/README.md)
- [ycy tunnel connect](../../../tunnel/connect/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
