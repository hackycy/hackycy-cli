# 02: 整版恢复与受管文件重启验证

**Status:** done

**Blocked by:** None (can start immediately)

**What to build:** 让维护者用自备的两套完整受管配置和依赖验证整版恢复及脱离管理进程的重启，找出可能让运行结果与磁盘记录不一致的中断点。

## 验证结果

[独立实例复现步骤与判定](../evidence/02-caddy-recovery-restart.md) · [完整实测记录](../evidence/02-caddy-recovery-restart.txt) · [验收测试](../../../acceptance/caddy_recovery_restart_test.go)

官方 v2.11.9 macOS arm64 标准构建通过整版条件恢复和完整材料重启验证。提交记录矛盾、错属和整对证书被替换时，Caddy 仍能启动，须由部署侧拦截。仅观察到 V10 重启无法证明回滚执行。构建仍为候选。

## 验收判据

- [x] 独立准备 V10 与 V11，分别记录本机端点、文件版本、后端标识和实际选证，使用根条件切换后再按新读回恢复 V10。
- [x] 在请求完成而回执丢失时，对比有执行证据与仅看到旧版的两组结果，不将后一组判成已回滚。
- [x] 分别保留完整旧套、完整新套和无法证明完整的替换结果，停管理进程后按受管 current.json 实际重启并核对客户端结果。
- [x] 复现目录不可写、材料缺失、损坏、错属及替换中断，列清部署侧必须拦截的情况和构建自身能提供的证据，禁止自动改用空模板。
- [x] 交付可复现步骤、环境和版本、期望与实际结果、失败或未验证的范围及证据。验证票可记录不支持的结论，相关能力仍须取得通过证据才能开放。

## 规格验收与协作

- **协作取证** [01.02 构建准入](../spec.md#1-首次启动与实例接管)，由 [T20](20-instance-preflight.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [09.05 断电和应急](../spec.md#9-断线与独立重启)，由 [T37](37-offline-emergency-recovery.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 技术验证，建议第 1 批。可并行的同批票有 [T01](01-caddy-conditional-write.md)、[T03](03-caddy-certificate-selection.md)、[T04](04-management-endpoint-isolation.md)、[T05](05-forwarding-error-evidence.md)、[T06](06-storage-durability.md)、[T07](07-proxy-server-command.md)。可立即开始。
- 直接后续票　[T20](20-instance-preflight.md)、[T24](24-not-found-preview.md)

## 规格与决策来源

- 规格　[4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D02 Caddy 证据](../../proxy-control-plane/issues/02-caddy-evidence.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
- [Caddy 管理接口调研](../../proxy-control-plane/research/caddy-admin.md)。调研仅说明证据范围，兼容性由独立实例实测判定。
