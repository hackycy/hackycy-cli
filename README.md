# hackycy-cli

[![License][license-src]][license-href]

hackycy的脚手架工具集

## 安装

### macOS & Linux

macOS 版需要 macOS 13 Ventura 或更新版本。

``` bash
curl -fsSL https://raw.githubusercontent.com/hackycy/hackycy-cli/main/scripts/install.sh | bash
```

### Windows

``` powershell
powershell -c "irm https://raw.githubusercontent.com/hackycy/hackycy-cli/main/scripts/install.ps1 | iex"
```

脚本默认将 `ycy` 安装到 `~/.hackycy/cli/bin/`，Windows 下为 `%USERPROFILE%\.hackycy\cli\bin\ycy.exe`。设置 `YCY_INSTALL_DIR` 可以指定安装目录，设置 `YCY_INSTALL_SKIP_PATH=1` 可以跳过 PATH 写入。

### 从旧版切换并清理 PATH

安装脚本会保留旧位置的程序和 PATH 条目。`ycy upgrade` 只更新当前运行的程序，不会改变安装位置。

**先确认新程序能正常输出版本，再清理旧 PATH。** 如果只在旧目录执行过 `ycy upgrade`，请先按上方说明重新安装。安装前检查 `YCY_INSTALL_DIR`，如果它仍指向旧目录，请取消该设置。若跳过了 PATH 写入，请手动加入新目录。以下步骤以默认安装目录为例。

清理 PATH 无需删除旧程序或 `~/.ycy-cli/config.json`。旧配置的处理方式见[配置与备份](#配置与备份)。

#### macOS 和 Linux

运行 `"$HOME/.hackycy/cli/bin/ycy" --version`，然后按所用的 Shell 编辑启动文件。

| Shell | 启动文件 | 要移除的内容 |
| --- | --- | --- |
| Zsh | `~/.zshrc` | `export PATH="$HOME/.ycy-cli/bin:$PATH"` |
| Bash | `~/.bashrc` 或 `~/.bash_profile` | `export PATH="$HOME/.ycy-cli/bin:$PATH"` |
| Fish | `~/.config/fish/config.fish` | 指向旧目录的 `fish_add_path` 行 |
| 其他 | `~/.profile` | PATH 中的 `$HOME/.ycy-cli/bin` |

如果同一行还添加了其他目录，只移除旧目录及相邻的一个分隔符。保留 `~/.hackycy/cli/bin`。在 Zsh 和 Bash 中，重新加载启动文件不会移除当前会话已加入 PATH 的旧目录，请重新打开终端验证。

Fish 的 [`fish_add_path`](https://fishshell.com/docs/current/cmds/fish_add_path.html) 还会将路径保存在 `fish_user_paths` 中。删除启动文件中的旧条目后，在 Fish 中运行以下命令，仅移除与旧目录完全匹配的条目。

```fish
while contains -- "$HOME/.ycy-cli/bin" $fish_user_paths
    set -l index (contains -i -- "$HOME/.ycy-cli/bin" $fish_user_paths)
    set -e fish_user_paths[$index]
end
```

在新终端中运行 `type -a ycy` 和 `ycy --version`。第一项应指向 `~/.hackycy/cli/bin/ycy`，结果中应不再出现旧路径。若 Shell 不支持 `type -a`，可用 `command -v ycy` 查看当前生效的路径。

#### Windows

1. 在 PowerShell 中运行 `& "$env:USERPROFILE\.hackycy\cli\bin\ycy.exe" --version`。
2. 在开始菜单搜索“编辑账户的环境变量”，打开**用户变量**中的 `Path`，选择“编辑”。
3. 仅删除 `%USERPROFILE%\.ycy-cli\bin` 对应的条目。它可能显示为完整路径，如 `C:\Users\用户名\.ycy-cli\bin`。保留 `%USERPROFILE%\.hackycy\cli\bin`，点击“确定”保存。
4. 退出终端应用并重新打开 PowerShell。运行 [`Get-Command ycy -All`](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/get-command) 和 `ycy --version`，确认优先使用新目录中的 `ycy.exe`，且结果中没有旧路径。

## 配置与备份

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

## 运行

``` bash
$ ycy --help
Usage: ycy [options] [command]

Options:
  -V, --version                output the version number
  -h, --help                   display help for command

Commands:
  export                       Export utilities
  config                        Manage ycy configuration
  git                          Git utilities
  npm                          npm utilities
  rm [options] [paths...]      Remove files/dirs, or smartly clean project artifacts when no path given
  fs [options] [directory]     Browse files in a directory (defaults to current directory)
  diff [options] <baseline-directory> <target-directory>
                               Compare two directories in a browser
  zip [options] [directory]    Zip a directory into a zip file
  tunnel                       Manage trusted tunnel clients and tunnel definitions
  upgrade                      Upgrade cli to the latest version
  help [command]               display help for command
```

### 将提交同步到另一个本地仓库

在标准版仓库内执行 `ycy git sync [commit|range|list] <target>`。需要 Git 2.45 或更高版本，两个仓库无需共同历史。目标路径必须指向工作区根目录，暂存区和工作区须干净，包括未被忽略的未跟踪文件。

只传目标路径时，终端会从源仓库当前 `HEAD` 可达的历史中列出最多 20 条最近的普通提交，由新到旧展示。确认所选的一条或多条提交后，命令按历史从旧到新同步。列表跳过首次提交、合并提交和浅克隆边界。脚本等非交互环境须显式传入提交、范围或列表。

假设标准版按顺序提交了 A、B、C、D。下表中的字母代表完整或唯一的短提交哈希。

| 选择方式 | 同步内容 |
| --- | --- |
| `D` | 仅 D 相对其父提交的改动 |
| `B..D` | C、D 的累计改动，排除 B |
| `B^..D` | B、C、D 的累计改动，包含 B |
| `B,D` | 依次合并 B 和 D，跳过 C |

```bash
# 交互选择提交并预览
ycy git sync ../merchant-a -d

# 先预览单个提交、连续范围或指定列表
ycy git sync a1b2c3d ../merchant-a --dry-run
ycy git sync "b2c3d4e^..d4e5f6a" ../merchant-a -d
ycy git sync b2c3d4e,d4e5f6a ../merchant-a -d

# 确认后去掉 -d，将选定的修复应用到商户工作区
ycy git sync b2c3d4e,d4e5f6a ../merchant-a
git -C ../merchant-a status
git -C ../merchant-a diff
```

范围须沿同一条线性历史从旧到新，按最终差异合并一次。`A..A` 为空，`A^..A` 只选 A。范围中如有合并提交，请改用列表。

列表按输入顺序依次试合并，可以选择不同分支的普通提交。逗号之间不加空格，不能重复选择或混用范围语法。跳过的提交可能包含必要的业务依赖，命令不会自动补选。

全部检查通过后只写入一次工作区。遇到冲突时，整个目标工作区保持原样。成功后请检查新增文件和差异，自行测试、暂存和提交。首次提交和合并提交只能作为被排除的范围起点。暂不支持子模块指针变更。

## License

[MIT](./LICENSE) License © [hackycy](https://github.com/hackycy)

<!-- Badges -->

[license-src]: https://img.shields.io/github/license/hackycy/hackycy-cli.svg?style=flat&colorA=080f12&colorB=1fa669
[license-href]: https://github.com/hackycy/hackycy-cli/blob/main/LICENSE
