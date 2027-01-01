# T02 · 整版恢复与受管文件重启验证

**V10 → V11 → V10 整版条件写回、完整 V10 和 V11 的独立重启均通过。** 在 macOS arm64 上，Caddy v2.11.9 也会加载提交依据矛盾、实例归属不符或整对证书被调换的材料。最后一种情况下，客户端拿到 V10 的证书，业务却由 V11 的后端响应。**部署侧必须在启动前独立核验。** 本票不开放构建或组合。

## 复现

在仓库根目录以普通用户运行[单机验收测试](../../../acceptance/caddy_recovery_restart_test.go)。下面沿用 [T01](01-caddy-conditional-write.md) 的官方 macOS arm64 发行包。已有核验过的候选构建时，可直接指定 `YCY_CADDY_BIN` 的绝对路径运行最后一条命令。需要 Unix 套接字、可用的回环端口和实际执行目录写权限限制的文件系统。

```sh
(
  set -eu
  dir=$(mktemp -d)
  trap 'rm -rf "$dir"' EXIT
  base=https://github.com/caddyserver/caddy/releases/download/v2.11.9
  archive=caddy_2.11.9_mac_arm64.tar.gz
  curl -fsSL "$base/$archive" -o "$dir/$archive"
  curl -fsSL "$base/caddy_2.11.9_checksums.txt" -o "$dir/checksums.txt"
  (cd "$dir" && grep "  $archive$" checksums.txt | shasum -a 512 -c -)
  tar -xzf "$dir/$archive" -C "$dir" caddy
  TMPDIR=/tmp YCY_CADDY_BIN="$dir/caddy" CGO_ENABLED=0 go test -tags=acceptance -count=1 -v \
    -run '^TestCaddyRecoveryRestart$' ./acceptance
)
```

[完整记录](02-caddy-recovery-restart.txt)仅整理空白。2027-01-01 03:20:56 UTC 起，macOS 26.5.1、Darwin 25.5.0 arm64、Go 1.27.5。核过发行包 SHA-512，二进制 SHA-256 为 `151fe2febcc0e7baf8a88d2e206953b813975aca3b0e35dd5573d826972caecd`，版本 `v2.11.9 h1:bhZtcRKQOq0fuLvEgCdPYvUxXyGn9kzjG4lh2332DTE=`，136 个标准模块。复测时确认 14 个分支均有 PASS，逐项保留输出。未设置变量会跳过，特权用户若仍可写目录会使该项失败。

### 实验边界

1. 每个分支用新临时目录模拟实例 A。分别生成 `V10/`、`V11/` 下的完整原生 `config.json`、`cert.pem`、`key.pem`、`manifest`。两套各有独立密钥和同名测试证书、不同服务器名和回环后端。清单记录实例、版本、配置原文和叶证书 DER 的 SHA-256。初始 `current.json` 与 `committed` 分别复制 V10 配置和清单。核对时另持有故障前的原值，检查两份配置、清单、证书指纹和公私钥配对。
2. 只在隔离目录用 `caddy run --config current.json`，固定 HOME 和 XDG 目录，禁用自动 HTTPS 和配置自动保存。管理客户端只连接目录内的 `admin.sock`。每次用 `GET /config/` 比较解析后的完整配置，携带原样根 ETag 用 `If-Match` 向 `POST /config/` 提交整份 JSON。每次写入由单独的测试子进程执行。它退出后，父进程负责观测、后端和进程启停。
3. 每次探测新建 HTTPS 连接，直拨回环入口，Host 和 SNI 均用 `recovery.test`。客户端只信任该步预期的测试证书，检查实际叶证书、未恢复会话、HTTP 200、节点标识、方法和带阶段标识的路径。重启先终止并等待原 Caddy 退出，再原地启动新进程。全程不重建启动文件、不使用 `--resume`、空模板或历史版兜底。异常材料仅在隔离实验中直接交给 Caddy，以区分原生行为和部署要求。

## 运行与回执

| 分支与期望 | 实际观测与判定 |
| --- | --- |
| [restore](02-caddy-recovery-restart.txt#L142) 先切至 V11，再按新读回恢复整套 V10 | 管理端 `/tmp/TestCaddyRecoveryRestartrestore493748250/001/admin.sock`，入口 127.0.0.1:62449。V10 根条件 `"/config/ a025f7766546ec37"` 写 V11 返回 200。重读后用 `"/config/ 44c3161cd5958b57"` 写 V10 返回 200。PID 72681 下后端端口 62450 → 62451 → 62450，证书指纹前缀 cc0c851a73a3 → 24a7861089a7 → cc0c851a73a3。PID 72684 重启后仍为 V10 |
| [lost-recorded](02-caddy-recovery-restart.txt#L187) 丢回执，另留执行记录，写后复核 | 写入方收到 EOF。记录含 V11 条件 17894d7c141376f3、V10 配置摘要 c83868fb1ab6… 和状态 200。重启前同一进程读回 V10、出示 e35c4fa7109e…、转发到 V10，能证实写回已执行。重启后再次核实 V10 |
| [lost-unknown](02-caddy-recovery-restart.txt#L224) 也丢回执，没有本机执行记录，仅在重启后观察 | 写入方收到 EOF，PID 72690 结束。PID 72697 由 V10 启动，配置、证书和后端均为 V10。只确认重启，**回滚执行历史未知**。与下行替换前中断的启动结果相同，不能由结果反推动作 |

两次丢回执均在真实恢复 POST 的响应边界注入。测试见证方读完 200 后向写入方返回 EOF，见证日志只用于证明故障时点。仅第一组另存 `restore.executed`，第二组核实记录缺失，重启前不再探测。两组均无补发。实际未决写入须先排除迟到风险，已在目标版则直接复核。[回滚成功](../spec.md#416-运行验证与整版恢复)还需要完整运行验证及原故障复查。

## 写入中断与独立重启

下表每组在中断前都已核实 V11。写入子进程结束后，原进程继续以 V11 证书转发至 V11。表中“拒启”是部署要求，实验另测了直接执行 Caddy 的结果。

| 分支与注入点 | 部署侧期望 | 实际启动与客户端结果 |
| --- | --- | --- |
| [before-rename](02-caddy-recovery-restart.txt#L260) 写完 V11 的 `next.json` 即退出 | 忽略暂存文件，从完整 V10 启动 | PID 72699 → 72705，V10 配置、证书与后端。V11 应用中断，无回滚写入 |
| [after-rename](02-caddy-recovery-restart.txt#L294) 同目录重命名后退出，提交记录仍为 V10 | 记录矛盾，拒启 | PID 72706 → 72714，直接运行加载 V11，证书和后端也为 V11，无法据此证明提交完整 |
| [committed](02-caddy-recovery-restart.txt#L329) 替换并写完 V11 提交记录即退出，无上报 | 从完整 V11 启动，保留补报依据 | PID 72717 → 72721，配置、证书与后端均为 V11 |
| [unwritable](02-caddy-recovery-restart.txt#L363) 目录改为 0500，尝试创建暂存文件，再恢复权限 | 运行已生效，重启恢复未更新 | 写入报 permission denied，完整 V10 未变。PID 72722 仍转发 V11，72725 启动为 V10 |
| [foreign-owner](02-caddy-recovery-restart.txt#L398) 提交记录归属改为实例 B | 与实例 A 不符，拒启 | PID 72729 加载 V11，证书和业务均正常，无法据此确认归属 |
| [substituted-pair](02-caddy-recovery-restart.txt#L433) V11 提交后，将 V10 整对文件复制到 V11 的引用路径 | 虽能配对，材料摘要不符，拒启 | PID 72730 仍出示 8e379e33c528…。重启 PID 72733 读回同一 V11 配置，转发到 V11，却出示 V10 的 ae3d5d6fc401… |

以下五组在 V11 完整提交后破坏一项。每次原进程均可读回 V11，仍出示 V11 证书并转发至 V11。**预期均须拒启**。直接运行均退出 1，回环客户端收到连接拒绝，未自动退回 V10 或空模板。

| 注入点 | 构建报错 |
| --- | --- |
| [删除 V11 私钥](02-caddy-recovery-restart.txt#L467) | `open V11/key.pem: no such file or directory` |
| [损坏 V11 证书](02-caddy-recovery-restart.txt#L507) | `failed to find any PEM data in certificate input` |
| [仅换成 V10 私钥](02-caddy-recovery-restart.txt#L547) | `private key does not match public key` |
| [删除启动文件](02-caddy-recovery-restart.txt#L587) | `open current.json: no such file or directory` |
| [截断启动 JSON](02-caddy-recovery-restart.txt#L622) | `unexpected end of JSON input` |

## 交接边界

- 按[独立重启规则](../spec.md#417-实例恢复材料与独立重启)，部署侧在启动前核对持久身份、环境与绑定、服务定义、实际构建、固定启动来源、数据目录、端点隔离、提交依据、权限、内容摘要和所有分版本依赖。证书另查配对、有效期、已知吊销及后端信任 CA。缺证或矛盾就拒启、留证，运行中则保留转发、停写待修，不按临时文件、时间或编号猜测。
- 本次是独立构建实验。写入方为测试进程，提交记录为实验清单，替换中断在指定步骤结束进程。未验证真实断电持久性、主控或 Agent 生命周期、60 秒连续观察、完整部署检查、自动回滚归因、真实网络迟到、跨环境隔离、自动签发、共享后端 CA、其他平台或构建。未运行产品管理请求、绑定和审计流程。
- [T20](../issues/20-instance-preflight.md) 和 [T99](../issues/99-caddy-compatibility.md) 汇总准入与组合，[T100](../issues/100-shared-ca-rollback.md) 和 [T37](../issues/37-offline-emergency-recovery.md) 分别验证完整回滚及离线应急流程。仅凭这里的 PASS 不得将候选列为兼容。
