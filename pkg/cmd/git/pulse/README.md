# ycy git pulse

扫描目录下的多个 Git 仓库，汇总最近一段时间各仓库的提交活动。

## 用法

```bash
ycy git pulse
ycy git pulse ~/workspace --days 7
ycy git pulse ../projects --days 30
```

- `[directory]` 可选，默认当前目录；递归扫描其中的 Git 仓库，跳过 `node_modules`、`vendor`、`dist`、`.cache` 等目录，不跟随符号链接。
- 未指定 `--days` 时在终端选择日期范围（今天、昨天、最近 3/7/30 天）；发现多个作者时会提示按作者筛选。
- 只读取各仓库当前 `HEAD` 的本地提交，不执行 `fetch` 或 `pull`。
- 运行 `ycy git pulse --help` 查看全部参数与默认值。

## 行为与限制

- 只识别直接包含 `.git` 目录的普通仓库；bare 仓库和 linked worktree（`.git` 是文件）不会被发现。嵌套仓库仍会继续发现。
- 无仓库时输出 `No Git repositories found.`；范围内没有提交时输出 `No commits found in the specified date range.`。
- 不可读的目录或读取失败的仓库会被跳过并给出警告，不会让命令失败。
- 非交互环境必须提供 `--days`，且只有不超过一个作者时才能不提问；否则报错要求交互终端。
- 取消选择以退出码 0 结束。命令为只读操作，不修改任何仓库。

## 相关命令

- [ycy git](../README.md)
- [ycy git heat](../heat/README.md)
- [根 README 命令索引](../../../../README.md#命令)
