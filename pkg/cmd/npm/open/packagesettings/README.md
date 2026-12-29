# ycy npm open package-settings

根据当前项目或工作区，在 npm 网站上打开包的设置页面（`https://www.npmjs.com/package/<name>/access`）。

## 用法

```bash
ycy npm open package-settings
ycy npm open package-settings --batch
```

- 从当前工作目录向上查找 `package.json`，遇到 `.git` 即停止。若当前目录属于工作区（`pnpm-workspace.yaml` 的 `packages` 优先，否则 `package.json` 的 `workspaces`），列出整个工作区的公开包；否则使用最近的 `package.json`。扫描忽略 `node_modules` 和 `.git`，不跟随符号链接。
- 只列出 `private` 不为 `true` 且名称合法的包；`private`、缺少名称或名称非法的包会被忽略。
- 未指定 `--batch` 时进入交互选择列表，可多次选择打开不同包；`--batch` 依次打开所有列出的包，不提示。

运行 `ycy npm open package-settings --help` 查看全部参数。

## 行为与限制

- 找不到 `package.json` 时报错 `no npm project found`；找到项目但没有可打开的公开包时输出 `No npm packages to open.` 并以退出码 0 结束。
- 非交互环境且发现了包时必须使用 `--batch`，否则报错要求交互终端。
- 只构造 URL 并交给系统浏览器打开，不检查 npm 登录状态，也不调用 npm 命令；页面是否需要登录由 npm 网站决定。
- 平台差异：macOS 使用 `open`，Linux 优先 `gio open`、否则 `xdg-open`，Windows 通过 ShellExecute 打开；其他平台不支持。
- 打开失败会汇总为 `failed to open N npm package settings page(s)` 并以退出码 1 结束；交互模式结束后显示 `Opened X · Pending Y · Failed Z` 汇总，存在失败时退出码为 1。

## 相关命令

- [ycy npm open](../README.md)
- [ycy npm](../../README.md)
- [根 README 命令索引](../../../../../README.md#命令)
