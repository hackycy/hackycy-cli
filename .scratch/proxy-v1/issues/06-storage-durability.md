# 06: SQLite、目录互斥与原子文件验证

**Status:** done

**Blocked by:** None (can start immediately)

**What to build:** 用可重复的进程和文件实验验证主控事务、状态目录独占，以及实例恢复材料在目标平台上的安全提交能力。

## 验证结果

[复现步骤与判定](../evidence/06-storage-durability.md) · [三组实测记录](../evidence/06-storage-durability.txt) · [事务与备份](../../../acceptance/proxy_storage_test.go) · [进程竞争与中断](../../../acceptance/proxy_storage_process_test.go) · [权限与恢复材料](../../../acceptance/proxy_storage_files_test.go)

关闭 CGO 的 SQLite 3.53.4 候选在 macOS arm64、Linux arm64 虚拟机和 Rosetta 下通过本票实验。备份须固定读快照，Unix 需控制文件创建权限。替换后中断可留下 V11 启动文件与 V10 提交记录，不能据此启动。Windows 两种架构和 Linux amd64 只有编译证据，Windows ACL、锁及替换仍待实机核验。未验证实际断电，不开放未经验证的组合。

## 验收判据

- [x] 用关闭 CGO 的纯 Go SQLite 候选方案在真实临时目录模拟多人提交、互斥启动和进程中断，核对业务、待办及审计没有部分提交。
- [x] 并发写入期间取得一致性备份，从副本验证数据在同一提交时点，记录所需配套信息。
- [x] 在独立进程中竞争主控目录与实例写权，第二方明确失败，原进程继续工作，正常退出后可重新取得。
- [x] 按平台核实私有权限、Windows ACL 和文件替换中断前后的可见结果，列出无法单靠文件替换识别的提交缺口与待实机核验项。
- [x] 交付可复现步骤、环境和版本、期望与实际结果、失败或未验证的范围及证据。验证票可记录不支持的结论，相关能力仍须取得通过证据才能开放。

## 规格验收与协作

- **协作取证** [01.03 接管资格](../spec.md#1-首次启动与实例接管)，由 [T27](27-authorized-takeover.md) 负责整项验收。
- **协作取证** [07.05 事务与幂等](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 技术验证，建议第 1 批。可并行的同批票有 [T01](01-caddy-conditional-write.md)、[T02](02-caddy-recovery-restart.md)、[T03](03-caddy-certificate-selection.md)、[T04](04-management-endpoint-isolation.md)、[T05](05-forwarding-error-evidence.md)、[T07](07-proxy-server-command.md)。可立即开始。
- 直接后续票　[T09](09-initial-administrator.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
