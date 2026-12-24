# hackycy-cli

[![License][license-src]][license-href]

hackycy的脚手架工具集

## 安装

### macOS & Linux

``` bash
curl -fsSL https://raw.githubusercontent.com/hackycy/hackycy-cli/main/scripts/install.sh | bash
```

### Windows

``` powershell
powershell -c "irm https://raw.githubusercontent.com/hackycy/hackycy-cli/main/scripts/install.ps1 | iex"
```

> Windows users upgrading from v0.0.46 or earlier must run this installer once before using `ycy upgrade`.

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

### 将一次提交同步到另一个本地仓库

在标准版仓库内执行 `ycy git sync <commit> <target>`。使用 Git 2.45 或更高版本，两个仓库无需共同历史。目标路径必须指向工作区根目录，暂存区和工作区须干净，包括未被忽略的未跟踪文件。

```bash
# 先预览文件变更和冲突
ycy git sync a1b2c3d ../merchant-a --dry-run

# 将修复应用到商户工作区
ycy git sync a1b2c3d ../merchant-a
git -C ../merchant-a status
git -C ../merchant-a diff
```

可使用完整或唯一的短提交哈希。命令只同步该提交相对其父提交的改动，保留可自动合并的定制代码。遇到冲突时，整个目标工作区保持原样。成功后请检查新增文件和差异，自行测试、暂存和提交。首次提交、合并提交和子模块指针变更暂不支持。

## License

[MIT](./LICENSE) License © [hackycy](https://github.com/hackycy)

<!-- Badges -->

[license-src]: https://img.shields.io/github/license/hackycy/hackycy-cli.svg?style=flat&colorA=080f12&colorB=1fa669
[license-href]: https://github.com/hackycy/hackycy-cli/blob/main/LICENSE
