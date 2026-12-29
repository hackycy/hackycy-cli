# ycy git

Git 工具集。

## 用法

```bash
ycy git <子命令> [参数]
```

运行 `ycy git --help` 查看全部子命令与全局参数。不带子命令时打印帮助并以退出码 1 结束。

## 子命令

| 子命令 | 说明 |
| --- | --- |
| [`cm`](cm/README.md) | 根据未提交的改动生成 Angular 风格的提交信息 |
| [`fork`](fork/README.md) | 不带 Git 历史地下载仓库（支持 GitHub/GitLab、公开/私有） |
| [`heat`](heat/README.md) | 显示最近提交中频繁变更的文件和目录 |
| [`pulse`](pulse/README.md) | 显示多个仓库最近的 Git 活动 |
| [`sync`](sync/README.md) | 将提交、线性范围或有序列表应用到干净的本地工作区，不暂存（Git 2.45+） |

## 相关命令

- [根 README 命令索引](../../../README.md#命令)
