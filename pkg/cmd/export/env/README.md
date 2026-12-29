# ycy export env

将目录中的 `.env` 文件内容导出为 JSON，可选择环境文件并与基础 `.env` 合并。

## 用法

```bash
ycy export env [dir]
ycy export env [dir] --env production
ycy export env [dir] --merge --env local --out env.json
```

- `[dir]` 可选，默认为当前工作目录。只读取该目录下一层的普通文件，不递归，也不跟随符号链接。
- 自动发现 `.env` 和 `.env.<name>` 文件，排除 `.env.example` 和 `.env.sample`。未指定 `--env` 时，只有一个候选会自动使用；有多个候选时在终端选择（`.env` 显示为 `default`，其余显示为后缀）。
- `-e, --env <name>` 直接选择 `.env.<name>` 文件并跳过交互；`--env default` 查找的是 `.env.default`，不是 `.env`。
- `--merge` 先把 `.env` 作为基底读入，再用所选环境文件覆盖同名键。
- `-o, --out <path>` 写入文件而不是标准输出；相对路径相对当前工作目录，而不是 `[dir]`。

运行 `ycy export env --help` 查看全部参数。

## 行为与限制

- 解析规则：支持 `export KEY=value`、`KEY=value` 和 `KEY: value`；键区分大小写，只允许 `A-Z a-z 0-9 _ . -`，不做变量展开或转义。引号值支持单引号、双引号和反引号，只有双引号内的字面 `\n`、`\r` 会转为换行和回车。无引号值会去除首尾空白，并在任意 `#` 处截断（即使前面没有空格）。后续文件中的同名键覆盖先前的键。
- 输出为单个扁平 JSON 对象，键排序、两空格缩进，所有值为字符串。标准输出模式先显示 `Exported variables:` 标题再输出 JSON；`--out` 模式不打印 JSON，成功时只显示写入路径。
- 写入文件时在同目录创建临时文件并原子替换；已有普通文件保留权限，新文件权限受 umask 影响。目标是指向现有文件的符号链接时替换其指向的文件；悬空符号链接和目录会被拒绝。
- 没有 `.env` 文件时报错 `No .env files found in <dir>`；`--env` 指定的文件不存在时也会报错。
- 非交互环境且有多个候选环境时必须用 `--env` 指定；只有一个候选时可自动完成。交互取消输出 `Cancelled` 并以退出码 0 结束，不读写文件。

## 相关命令

- [ycy export](../README.md)
- [根 README 命令索引](../../../../README.md#命令)
