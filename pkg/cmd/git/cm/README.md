# ycy git cm

根据未提交的改动生成 Angular 风格的提交信息，可选暂存、提交并推送。

## 用法

```bash
# 只生成并打印提交信息
ycy git cm
ycy git cm --dry-run

# 只用已暂存内容生成并提交，然后推送到 origin
ycy git cm --staged --push

# 选择要暂存的文件，生成并提交，再推送到 upstream
ycy git cm --stage --stage-push upstream

# 暂存全部改动，带 scope 生成中文提交信息
ycy git cm --stage-all --scope --lang zh
```

- 不带暂存或提交相关参数（或只带 `--dry-run`）时只生成并打印提交信息，不暂存、不提交、不推送。
- `-S, --staged`：只使用已暂存内容，然后提交。
- `-s, --stage`：先打开文件多选列表选择要暂存的文件，再生成并提交；之前已暂存但本次未选中的已跟踪文件会从索引恢复。
- `-a, --stage-all`：先执行 `git add -A`，再生成并提交。
- `-c, --stage-push [remote]`：等价于 `--stage` + 提交 + 推送；`-p, --push [remote]` 在创建提交后推送，须与暂存或提交类参数一起使用。省略 remote 时默认 `origin`。
- `-b, --body` 允许生成简短正文；`-o, --scope` 要求包含 scope；`-l, --lang` 可选 `en`（默认）或 `zh`。
- `--profile` 指定 CM 配置档，优先于 `YCY_CM_PROFILE` 和默认配置档；`--timeout-ms` 设置请求超时（至少 1000 毫秒）。

运行 `ycy git cm --help` 查看全部参数与默认值。

## 行为与限制

- 需要已配置的 CM 配置档（[`ycy config cm add`](../../config/cm/README.md)），或通过 `YCY_CM_BASE_URL`、`YCY_CM_MODEL`、`YCY_CM_API_KEY` 环境变量提供。模型接收的是本地提取的 diff 和文件证据，`.env`、密钥、证书等敏感路径的内容不会发送，锁文件和构建产物只发送元数据。模型请求只发送一次，不重试。
- 模型输出必须是 Angular 风格：`type: subject` 或 `type(scope): subject`，类型限于 `feat`、`fix`、`docs`、`style`、`refactor`、`perf`、`test`、`build`、`ci`、`chore`、`revert`；不带 `--body` 时不接受多行正文。
- 无改动时分别提示 `No uncommitted changes.` 或（`--staged` 时）`No staged changes.`。`--stage-all --dry-run` 不会暂存，并按全部未提交改动生成。
- 提交前会再次确认工作区与索引快照没有变化；生成后改动发生变化时不会提交。Git hooks 正常执行，不会跳过 hooks。提交确认默认 Yes，拒绝或取消时保留已暂存内容。
- 推送使用 `git push -u <remote> <当前分支>`，不进行交互式凭据提示（credential helper 仍可用）；detached HEAD 无法推送。推送失败时本地提交保留，需要手动推送。
- 非交互环境只能使用不提问的组合：无参数、`--dry-run`、`--staged --dry-run`、`--stage-all --dry-run`；其他组合会要求交互终端。
- 子模块条目不会出现在证据和暂存选择中。

## 相关命令

- [ycy git](../README.md)
- [ycy config cm](../../config/cm/README.md)
- [根 README 命令索引](../../../../README.md#命令)
