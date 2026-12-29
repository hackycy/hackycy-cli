# ycy upgrade

从 GitHub 最新正式发布下载并更新当前运行的 `ycy` 可执行文件。

## 用法

```bash
ycy upgrade
```

命令没有位置参数或标志，也不需要交互确认。运行 `ycy upgrade --help` 查看全局参数。

## 行为与限制

- 只更新当前可执行文件本身：不读取 `YCY_INSTALL_DIR`，不改变安装位置，也不修改 PATH。程序所在目录需要当前用户可写，否则会因写入候选文件失败而退出；命令不会自动提权。
- 请求 GitHub 最新 release，按 semver 比较版本；当前版本已是最新或更新时提示无需更新并成功结束。当前版本为空或不是合法 semver 时报错。
- 只支持已发布的平台资产：macOS、Linux、Windows 的 amd64/arm64。
- 下载后校验 SHA-256（优先使用 release asset 的 digest，其次 release 的 `SHA256SUMS`），并用新程序的 `--version` 输出验证版本。校验失败、空下载或 HTTP 状态错误会中止更新，但按当前实现这些中止以退出码 0 结束；其他错误以退出码 1 结束。
- 更新由脱离终端的 updater 完成：命令先退出，随后把当前程序改名为备份并换入新程序，失败时回滚。命令成功时提示更新将在 `ycy` 退出后完成。
- 如果同目录存在进行中的更新事务，会报 `an update is already in progress`。
- 网络请求使用系统代理环境变量（如 `HTTPS_PROXY`）。

## 相关命令

- [根 README 命令索引](../../../README.md#命令)
