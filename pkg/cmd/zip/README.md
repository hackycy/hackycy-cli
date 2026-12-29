# ycy zip

将目录打包为 zip 文件，打包完成后在系统文件管理器中显示或打开。

## 用法

```bash
ycy zip
ycy zip ./project
ycy zip ./project -d myapp
ycy zip ./project -w
```

- 可选目录参数默认为当前目录。命令需要交互式终端，会依次让你选择：工作区中的包（检测到 monorepo 时）、要打包的源目录（`dist`、`build`、`out`、`release`、`public` 等候选或包根目录）、文件匹配模式（默认 `**/*`，另有 `**/*.html`、`**/*.js`、`**/*.css`、`assets/**/*`、`static/**/*`），最后确认输出文件名。
- 输出路径固定为所选源目录下的 `<名称>.zip`。默认名称依次取 `git origin` 的仓库名、`package.json` 的 `name`、包根目录名，可在确认步骤修改。
- `-d, --with-dir <name>` 为压缩包内的所有条目加上 `<name>/` 顶层目录。
- `-w, --without-open` 不打开生成的 zip 文件。默认在成功后显示或打开文件：macOS 使用 `open -R`，Linux 使用 `xdg-open`，Windows 使用 `start`；打开失败只给出警告。

运行 `ycy zip --help` 查看全部参数与默认值。

## 行为与限制

- 非交互环境会报 `zip requires an interactive terminal`，没有非交互模式。
- 只包含普通文件；跳过任何以 `.` 开头的文件和目录（如 `.git`、`.env`）以及符号链接。不应用 `.gitignore`，`node_modules`、`dist` 等目录只要匹配所选模式就会被打包。输出文件本身不会被打进压缩包。
- 压缩包在内存中整体构建，源目录很大时内存占用与内容大小相当。
- 输出文件已存在时会原子替换并保留已有文件的权限，写入失败不会破坏原文件。若源目录中已有另一个不同名的 zip 且匹配所选模式，它会被一并打包。
- 没有匹配文件或过滤后为空时会提示错误。

## 相关命令

- [根 README 命令索引](../../../README.md#命令)
