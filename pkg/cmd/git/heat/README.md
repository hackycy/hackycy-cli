# ycy git heat

显示当前仓库最近提交中频繁变更的文件和目录。

## 用法

```bash
ycy git heat
ycy git heat -n 50 --type files --sort count
ycy git heat --days 14 --relative-time --query src/
```

- 默认检查最近 20 条提交（`-n, --limit`）或最近若干天（`-d, --days`），二者只能选其一；按目录（`--type directories`，默认）或文件（`--type files`）汇总。
- `--sort` 可选 `path`（默认）或 `count`；`--relative-time` 将 Changed at 显示为相对时间。
- `--query` 只高亮包含指定文本的路径，不会过滤结果。
- 在仓库任意子目录中运行都会作用于整个仓库。运行 `ycy git heat --help` 查看全部参数与默认值。

## 行为与限制

- 只统计修改（M）、新增（A）、删除（D）、重命名（R）、复制（C）；重命名和复制只统计目标路径。
- 文件行的 Total 是该路径出现在提交中的次数；目录行取每个文件的直接父目录（不递归汇总），根目录下的文件归为 `.`。
- Changed at 取该路径最近一次变更的提交日期，绝对时间不带时区；最新和最旧的条目分别标记 `(latest)`、`(earliest)`。
- 只读取当前 `HEAD` 可达的本地历史，不获取远端更新；只读操作，不修改仓库。
- 没有结果时输出 `No changed files found in the selected range.`。非交互环境可正常运行。

## 相关命令

- [ycy git](../README.md)
- [ycy git pulse](../pulse/README.md)
- [根 README 命令索引](../../../../README.md#命令)
