# ycy rm

删除指定文件或目录；不带路径时进入智能清理，扫描并清理当前项目的常见产物。

## 用法

```bash
# 交互确认后删除指定目录
ycy rm dist build

# 跳过确认（可用于脚本）
ycy rm --force node_modules

# 交互选择智能清理动作
ycy rm
```

- 传入路径时删除这些文件或目录，支持相对和绝对路径。不存在的路径会逐个提示 `not found, skipping` 并继续处理其余路径；没有有效路径时输出 `No valid paths to delete.` 并以退出码 0 结束。
- 不带路径时进入智能清理：先选择清理动作，再扫描并确认要删除的目录。支持当前目录的 `dist`、`node_modules`、锁文件（`package-lock.json`、`yarn.lock`、`pnpm-lock.yaml`、`bun.lock`、`bun.lockb`）、AI 工具配置目录（`.claude`、`.agents`、`.cursor`、`.copilot`、`.windsurf`、`.aider`），以及递归清理 monorepo 中的 `dist` 或 `node_modules`。
- `-f, --force`：跳过删除确认。智能清理仍需要选择动作，只跳过目标多选。
- `-d, --depth <n>`：递归扫描的最大深度，默认 5，仅对两种 monorepo 递归动作生效。

运行 `ycy rm --help` 查看全部参数与默认值。

## 行为与限制

- 删除使用 `os.RemoveAll`，没有回收站或撤销。
- 非交互环境（没有 TTY 或 `CI` 生效）只有“明确路径 + `--force`”可以执行；未带 `--force` 的明确删除和任何智能清理都会以 `rm requires an interactive terminal` 失败。
- 智能清理的递归扫描不进入以 `.` 开头的目录，跳过 `.git`、`.svn`、`.hg`、`__pycache__`，也不跟随目录符号链接。明确路径按给定内容删除，不做受保护路径检查；确认前的提示（目标是当前目录/父目录、目标在当前目录之外、重复目标）只是警告，不阻止删除。
- 有效的符号链接只删除链接本身，不删除它指向的内容；断开的符号链接按不存在跳过。
- 单项删除失败会显示 `skipped: <错误>`，但命令仍以成功结束（退出码 0），不会中止其余删除。
- 交互模式下，富终端使用全屏列表（上下选择、`/` 过滤），纯 TTY 使用序号输入；`q`、`quit`、`cancel` 取消。

## 相关命令

- [根 README 命令索引](../../../README.md#命令)
