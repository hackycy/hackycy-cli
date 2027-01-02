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

从旧版切换、清理旧 PATH 或处理旧配置见[从旧版切换并清理 PATH](docs/migrate-from-old-version.md)。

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
| [`proxy`](pkg/cmd/proxy/README.md) | 运行代理控制面和内嵌管理台，管理本地账号、总控权限、环境成员角色、实时通知及浏览器和脚本会话 |
| [`rm`](pkg/cmd/rm/README.md) | 删除文件/目录；不带路径时智能清理项目产物 |
| [`upgrade`](pkg/cmd/upgrade/README.md) | 更新 ycy 到最新版本 |
| [`zip`](pkg/cmd/zip/README.md) | 将目录打包为 zip 文件 |

## License

[MIT](./LICENSE) License © [hackycy](https://github.com/hackycy)

<!-- Badges -->

[license-src]: https://img.shields.io/github/license/hackycy/hackycy-cli.svg?style=flat&colorA=080f12&colorB=1fa669
[license-href]: https://github.com/hackycy/hackycy-cli/blob/main/LICENSE
