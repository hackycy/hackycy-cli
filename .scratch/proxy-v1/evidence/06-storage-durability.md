# T06 · SQLite、目录互斥与原子文件验证

**macOS arm64 与 Linux arm64 虚拟机上的实验通过。** 同一事务可以共同保存 Host、版本、请求结果、待办和审计。在线备份要固定读快照，才能把副本准确标为起始版本。实例目录中，`current.json` 已是完整 V11 时，提交记录仍可能指向 V10。此时须拒绝启动，不能单凭文件替换认定已提交。

这是技术验证。测试进程模拟一个主控和实例 A 的写入方，未启用产品能力。Windows、实际断电和不同服务账号的权限隔离仍缺运行证据。

## 复现

在仓库根目录使用 Go 1.27.5 和普通用户的本地临时目录。只有验收测试引入 [go-sqlite3](../../../go.mod) v0.35.3，使用其 Go 实现和 SQLite 3.53.4，WAL 模式，写连接设为 `synchronous=FULL`。无需外部数据库、Caddy 或用户数据。

```sh
CGO_ENABLED=0 go test -tags=acceptance -count=1 -v -run '^TestProxyStorage' ./acceptance
```

Windows 在 NTFS 上用 PowerShell 运行，另验仓库已有的宽松 DACL 拒绝用例。

```powershell
$env:CGO_ENABLED = '0'
go test -tags=acceptance -count=1 -v -run '^TestProxyStorage' ./acceptance
go test -count=1 -v ./internal/windowsacl
```

[原始记录](06-storage-durability.txt)始于 2027-01-01 09:59:01 UTC，测试行号对应提交 `0e3ed7e`。先在 macOS 上用 `CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> go test -c -tags=acceptance -o <binary> ./acceptance` 构建六个目标，用 `go version -m <binary>` 核对构建设置。将测试二进制单独放到对应环境，以 `<binary> -test.run '^TestProxyStorage' -test.v` 运行。每次使用新目录，测试结束自动清理。记录包括环境、进程、故障点和读回值，去除行尾空白。复测时 PID、赢家、时间和副本摘要可变。

| 目标 | 执行环境与结果 |
| --- | --- |
| [darwin/arm64](06-storage-durability.txt#L37) | macOS 26.5.1，Darwin 25.5.0，APFS，原生执行通过 |
| [linux/arm64](06-storage-durability.txt#L170) | Lima 2.3.2，VZ，Alpine 3.23.8，内核 6.18.60-0-virt，虚拟磁盘 ext4，执行通过。使用 `template:alpine-3.23`、`--plain --mount-none`，在客机内设 `TMPDIR=$HOME` |
| [darwin/amd64](06-storage-durability.txt#L308) | 同一台 Mac 经 Rosetta 执行通过，待 Intel 实机验证 |
| [linux/amd64 与 windows/{amd64,arm64}](06-storage-durability.txt#L24) | 仅交叉编译通过，未取得运行结论 |

## 主控事务与中断

[SQLite 实验](../../../acceptance/proxy_storage_test.go)从 `shop.test` 指向 `seed.backend.test` 的 V10 开始。每笔请求在一个 `BEGIN IMMEDIATE` 中更新 Host，添加版本、请求结果、待办和审计。各表独立比较完整的版本与请求序列，另核 Host 当前后端和 `PRAGMA integrity_check`。任一表少行、多行或版本错配均失败。

| 操作和期望 | 实测 |
| --- | --- |
| [两个连接同时提交](06-storage-durability.txt#L130)，只允许一方先写，另一方不能看到中间结果 | bob 先取得写权，alice 收到 `SQLITE_BUSY` 且只能读到完整 V10。先提交 bob 再让 alice 重试，关闭所有连接后重开，V11 属于 bob，V12 属于 alice，Host 指向 alice |
| [最后一条审计插入被拒绝](06-storage-durability.txt#L154)，前面的写入也须撤销 | 临时触发器返回 `SQLITE_CONSTRAINT_TRIGGER`。显式回滚后同连接只见 V10，解除故障后重试，重开只增加一笔完整 V11。仅让语句 `ABORT` 仍会把前面的改动留在未结束的事务中 |
| [提交前强制终止](06-storage-durability.txt#L92)，不应出现任何 V11 数据 | 写进程将缓存限制为两页，所有插入完成后停在提交前，WAL 已有 28,872 字节。父进程强制终止并等待退出，新连接只读到 V10 |
| [提交后、业务回执前强制终止](06-storage-durability.txt#L98)，V11 不能丢失 | `COMMIT` 已返回，WAL 有 41,232 字节。终止后重开，Host 指向 alice，V11 的请求结果、待办和审计齐全 |

[子进程](../../../acceptance/proxy_storage_process_test.go)只通过管道通知父进程已到指定步骤，然后等候指令。故障分支由父进程调用 `Process.Kill` 并等待退出。没有在提交系统调用内部注入故障，也没有对外发送产品回执。

## 同一时点的备份

1. 在 V11 保存主控身份 `server-A`、恢复代次 1 及测试密钥版本标识。记录 UTC 时间，备份连接先开启读事务并读 V11。用 `BackupInit` 和 `Step(1)` 复制第一页，确认仍有 11/12 页待复制。
2. 另一连接提交 V12，同时更换密钥版本标识。先读取在线库核实 V12，再复制剩余页并关闭备份。将副本主文件单独移到新目录，不带原库或副本的 WAL、SHM。计算 SHA-256，以只读连接核对完整性、Host、所有记录、主控身份、恢复代次和密钥版本。
3. [固定读快照](06-storage-durability.txt#L137)时，来源 `server.db`，读快照开始于 09:59:11.238630 UTC，期望和实际均为 V11、`master-1/data-1`。副本 SHA-256 为 `ad1d8f6654e99ce3fe0845d73bca5642deeea7d0684dfe92128231badd523eaf`。时间是开始观测值，精确版本由库内记录确认。
4. [不保持读事务的对照](06-storage-durability.txt#L144)也从 V11 开始，同样在复制期间写入 V12。实测副本整体推进到 V12、`master-2/data-2`，没有混版。若仍标为 V11，会配错版本与密钥。

测试只存版本标识。实际备份须分开保管配套密钥，保留来源、主控身份、恢复代次、时点、所需密钥版本和完整性依据。摘要不能单独证明来源可信。未验证产品全部表、加密材料、备份导入或恢复后的重放阻断，交由 [T90](../issues/90-consistent-backup.md) 及后续票验收。

## 目录互斥与私有权限

- [独立进程竞争](06-storage-durability.txt#L107)分别使用不同的主控目录和实例目录。同目录复用固定的 `.writer.lock`，持锁期间不删除或替换。Unix 用非阻塞排他 `flock`。第二方必须明确输出 `writer-busy` 并以 1 退出，其他错误或等待超时均不算互斥成功。主控 20213 在 20214 被拒后提交 V11，正常退出后 20215 提交 V12。实例进程 20218 在 20221 被拒后仍能准备材料，退出后 20222 也能取得写权并写入。只验证遵守同一锁协议的本机进程。
- [Unix](../../../acceptance/proxy_storage_unix_test.go) 在独立子进程设置 `umask 077`。[目录及文件](06-storage-durability.txt#L39)均属于当前用户，目录为 `0700`，锁、数据库、WAL、SHM、备份、恢复材料及候选文件均为 `0600`。[对照组](06-storage-durability.txt#L159)在相同私有目录下用 `022`，数据库、WAL、SHM 和备份均为 `0644`。不能假定驱动默认创建私有文件。对照组 PASS 仅表示完成观测。未验证额外 ACL、其他用户的实际访问或跨文件系统替换。
- [Windows](../../../acceptance/proxy_storage_windows_test.go) 待实机验证。用已有 `internal/windowsacl` 建立受保护的可继承目录 DACL，逐个读回实际生成的文件 DACL，预期只有当前用户、SYSTEM、Administrators 的继承授权。还需验证 `LockFileEx` 同一字节的排他冲突与释放、`MoveFileEx` 替换及写穿标志、读者占用文件时的失败与保留现场、不同服务账号的最小权限。交叉编译不能证明 NTFS 上的结果。

## 实例恢复材料

[文件实验](../../../acceptance/proxy_storage_files_test.go)使用实例 A、绑定代次 1 的简化 JSON 和分版本依赖。每组从完整 V10 开始，持锁写完 V11 依赖、配置和同目录候选文件，逐个同步并关闭。Unix 在准备后和每次成功发布后同步父目录。对照下表在指定位置终止进程，父进程核对全部字节与权限。两套配置及依赖均须保留。

| 终止时点 | 预期与实测的 `current.json` / `committed` | 恢复判断 |
| --- | --- | --- |
| [替换前](06-storage-durability.txt#L50) | V10 / V10，另有完整的 `next.json` | 候选不算提交，只能核验旧套 |
| [替换返回后，更新提交记录前](06-storage-durability.txt#L63) | V11 / V10，候选已移走 | 记录矛盾，启动前拒启，运行中保留现场并停写 |
| [新提交记录也替换后](06-storage-durability.txt#L75) | V11 / V11，候选已移走 | 只有此组具备相符的 V11 文件和记录，仍须核实完整提交依据 |

后两组的启动文件完全相同。仅看这个文件，无法判断依赖是否完整且属于当前实例、实际构建和绑定是否匹配、运行验证是否通过、提交记录是否持久或上报是否送达。不能用时间戳、版本号或暂存文件推测。测试未观察替换调用内部的所有瞬间，未验证控制器缓存、断电、磁盘写满、网络文件系统或全部记录一起回退。实机需在目标卷上重复中断与重启，核实文件、目录、数据库和独立记录。完整部署检查与真实重启仍由 [T30](../issues/30-recovery-materials.md)、[T31](../issues/31-independent-startup.md) 等验收。

**交接范围。** [T09](../issues/09-initial-administrator.md) 可复用实验结论，仍须独立完成产品初始化和权限验证。本票只给 [T27](../issues/27-authorized-takeover.md) 的 01.03 提供目录竞争证据，给 [T97](../issues/97-replay-boundaries.md) 的 07.05 提供事务中断证据。管理授权、同键去重、API、Agent、Caddy 运行与生产恢复未在此执行。未取得通过证据的组合不开放。
