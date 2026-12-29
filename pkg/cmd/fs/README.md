# ycy fs

在浏览器中浏览指定目录，按需开启文件管理、账户认证和可续传上传。

## 用法

```bash
ycy fs
ycy fs ./project -p 8080 --manage
ycy fs ./project --account alice:secret123 --safe-html
ycy fs ./project -a 127.0.0.1 --manage --chunked-upload --upload-chunk-size 16
```

- 可选目录参数默认为当前目录，所有访问都被限制在该根目录内。启动后打印访问地址、绑定地址和各项开关状态；不会自动打开浏览器。
- 默认绑定 `0.0.0.0:1204`（`-a, --address`、`-p, --port` 可改，端口 `0` 由系统分配），默认没有身份认证。只在本机使用时可绑定 `127.0.0.1`；`--account user:pass` 可重复指定多个账户并启用登录。
- `-m, --manage` 开启文件管理：创建目录、重命名、复制、移动、删除、上传、文本编辑、服务端 URL 下载和压缩包解压。未开启时页面只读，修改接口返回 403。默认关闭。
- `--account` 的用户名为 1–64 位 `A-Z a-z 0-9 . _ -`，密码为 5–256 个字符。会话持久化到 `--session-dir`（默认按浏览目录保存在平台状态目录），空闲过期时间由 `--session-idle-days` 设置，默认 7 天。
- `--chunked-upload` 配合 `--manage` 启用可续传的大文件上传（大于 20 MiB，分块 4–16 MiB，默认 8 MiB）；`--upload-chunk-size` 设置分块大小。
- `--safe-html` 将 HTML/XHTML 原文件作为沙箱下载而不是内联展示。
- 对应环境变量为 `YCY_FS_SESSION_IDLE_DAYS`、`YCY_FS_CHUNKED_UPLOAD`、`YCY_FS_UPLOAD_CHUNK_SIZE_MIB` 和 `YCY_FS_SESSION_DIR`。

运行 `ycy fs --help` 查看全部参数与默认值。

## 行为与限制

- 默认监听所有网卡且没有认证时，局域网内任何人都能读取浏览根目录下的文件，启动日志会给出警告。使用 `-a 127.0.0.1` 或 `--account` 保护服务。
- 默认内联提供 HTML/XHTML 且没有沙箱；开启 `--manage` 时页面可以调用文件管理接口。浏览不可信内容时使用 `--safe-html`。
- 上传不会覆盖已有文件，重名时自动改名为 `name (1).ext`；直接上传的单文件上限为 1 GiB。删除递归且立即生效，没有服务端二次确认。复制也会自动改名，移动和重命名不覆盖已存在的目标。
- 文本编辑要求携带文件的 SHA-256 修订号，只编辑已有的普通文件，大小上限 10 MiB，并保留原编码和权限。
- 开启 `--manage` 后可解压常见压缩包，需要 7-Zip 运行时（内置、PATH 中的 `7zz`/`7z`，或下载缓存到平台状态目录）；解压前检查磁盘空间，失败不会留下半成品。
- 修改类请求必须带有与请求主机匹配的 `Origin` 请求头，没有 `Origin` 的请求不能修改。根目录本身不能被删除或重命名。
- 浏览、预览和下载不需要 `--manage`；文本预览上限为 10 MiB，图片、视频、音频和 PDF 按类型提供。
- 前台运行，Ctrl-C 或 SIGTERM 停止服务，取消进行中的任务并清理未完成的分块上传暂存文件。

## 相关命令

- [ycy diff](../diff/README.md)
- [根 README 命令索引](../../../README.md#命令)
