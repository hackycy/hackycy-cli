# 配置与备份

Fork、CM 和已保存的 Tunnel 连接共用 `~/.hackycy/cli/config.json`。首次保存凭据或计算 Tunnel 客户端实例 ID 时，CLI 会复用已有的有效主密钥，或在首次初始化时生成一把随机主密钥。安装、查看帮助、查询版本和查看空配置列表都不会生成密钥。

| 系统 | 主密钥位置 |
| --- | --- |
| macOS | `~/Library/Application Support/hackycy/cli/config.key` |
| Linux | `~/.local/share/hackycy/cli/config.key`，设置了绝对路径的 `XDG_DATA_HOME` 时使用 `$XDG_DATA_HOME/hackycy/cli/config.key` |
| Windows | `%LOCALAPPDATA%\hackycy\cli\config.key`，未设置时使用 `%USERPROFILE%\AppData\Local\hackycy\cli\config.key` |

**请分别妥善保管配对的配置和密钥。** 配置中的 Token 和 API Key 已加密，拿到两个文件的人可以解密凭据。换机时将配对文件恢复到目标系统的对应位置，并保留私有权限。macOS 和 Linux 下两个 `cli/` 目录的权限为 `0700`，两个文件为 `0600`。Windows 使用当前用户的私有访问控制列表。

删除最后一条凭据后，CLI 仍会保留主密钥和配置中的 `keyId`。密钥不会自动轮换。首次创建密钥时，所在文件系统需要支持硬链接，以防并发写入覆盖已有密钥。

如果密钥丢失、损坏或与 `keyId` 不匹配，CLI 会停止解密和写入。此时仍可列出 Fork 和 CM 的配置摘要，也可通过 `YCY_CM_API_KEY` 使用环境中的凭据。请恢复原始配对文件。永久丢失密钥后无法恢复原凭据。若要从头配置，先将剩余文件移到安全位置，再重新录入凭据。

**旧版配置不兼容。** 新版不会读取、迁移或删除 `~/.ycy-cli/config.json`。首次使用时请重新配置 Fork、CM 和 Tunnel 连接。新密钥会生成新的 Tunnel 客户端实例 ID。FRP、Tunnel 服务和客户端的运行目录、FS 会话及 7-Zip 缓存路径均保持不变。
