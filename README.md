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

清理 PATH 无需删除旧程序或 `~/.ycy-cli/config.json`。旧配置的处理方式见[配置与备份](internal/appconfig/README.md)。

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

## 命令

在终端运行 `ycy --help` 或 `ycy <command> --help` 查看全部子命令、参数和默认值。各命令的用法、示例与行为限制见命令所属包目录下的文档：

| 命令 | 说明 |
| --- | --- |
| [`config`](pkg/cmd/config/README.md) | 管理 ycy 配置 |
| [`diff`](pkg/cmd/diff/README.md) | 在浏览器中比较两个目录 |
| [`export`](pkg/cmd/export/README.md) | 导出命令输出 |
| [`fs`](pkg/cmd/fs/README.md) | 在浏览器中浏览目录 |
| [`git`](pkg/cmd/git/README.md) | Git 工具集 |
| [`npm`](pkg/cmd/npm/README.md) | npm 工具集 |
| [`rm`](pkg/cmd/rm/README.md) | 删除文件/目录；不带路径时智能清理项目产物 |
| [`tunnel`](pkg/cmd/tunnel/README.md) | 管理可信 Tunnel 客户端与隧道定义 |
| [`upgrade`](pkg/cmd/upgrade/README.md) | 更新 ycy 到最新版本 |
| [`zip`](pkg/cmd/zip/README.md) | 将目录打包为 zip 文件 |

## License

[MIT](./LICENSE) License © [hackycy](https://github.com/hackycy)

<!-- Badges -->

[license-src]: https://img.shields.io/github/license/hackycy/hackycy-cli.svg?style=flat&colorA=080f12&colorB=1fa669
[license-href]: https://github.com/hackycy/hackycy-cli/blob/main/LICENSE
