# ycy git fork

不带 Git 历史地下载仓库（支持 GitHub、GitLab 和自建实例，公开或私有），得到一份普通目录。

## 用法

```bash
ycy git fork owner/repo
ycy git fork https://github.com/owner/repo#main ./dest
ycy git fork gitlab.com/group/subgroup/project ../project
ycy git fork work:group/project
```

- `<repo>` 可以是 `owner/repo`（默认 GitHub）、`host/owner/repo`、完整 URL，或以 `alias:owner/repo` 引用 [`ycy config fork add`](../../config/fork/README.md) 配置的实例。可用 `#ref` 追加分支或标签。
- `[dest]` 可选，默认使用仓库名；相对路径基于当前工作目录。
- 优先通过提供方 API 下载并解压归档；默认分支查询或归档下载失败时，退回到 `git clone --depth=1 --single-branch`，成功后删除 `.git` 目录。
- 运行 `ycy git fork --help` 查看全局参数；命令本身没有 flag。

## 行为与限制

- 目标目录已存在且非空时，必须先确认才会继续（默认 Yes）；确认后会在下载前递归删除现有内容，后续失败不会恢复。不要把它指向当前目录或重要目录。取消覆盖确认时不会修改目标；非交互环境遇到非空目标会报错要求交互终端。
- 使用归档时只接受普通文件和目录，跳过符号链接和硬链接，拒绝绝对路径和 `..` 等不安全路径；限制为解压后 1 GiB、50,000 个条目。
- 私有仓库需要先在 `ycy config fork add` 中配置提供方实例与 Token；认证失败会提示检查 Token。
- 不创建 Git 仓库（没有 `.git`），不保留历史，也不提交或推送。失败时目标目录可能包含部分替换或解压的文件。
- 默认分支查询失败时会直接使用 `git clone` 的远端默认分支。

## 相关命令

- [ycy git](../README.md)
- [ycy config fork](../../config/fork/README.md)
- [根 README 命令索引](../../../../README.md#命令)
