# 31: 无管理进程的独立启动检查

**Status:** ready-for-agent

**Blocked by:** [T30 原子提交实例恢复材料](30-recovery-materials.md)

**What to build:** 即使主控和 Agent 均离线，部署侧也能在 Caddy 启动前独立判断本机材料是否可信，并留下真实启动结果。

## 验收判据

- [ ] 核对持久身份、服务定义、固定 current.json 来源、数据目录、构建与端点隔离，不使用 Caddyfile、--resume、--watch 或动态加载器。
- [ ] 核验完整提交、权限、依赖、证书私钥匹配、有效期、已知吊销及后端信任 CA。只有已核实首次部署可用初始化模板。
- [ ] 分别使用完整、缺失、错属、损坏和提交记录矛盾的材料启动测试实例，异常拒启并本机留证，不按时间或版本号猜测。
- [ ] 成功启动后重查真实加载与监听，用独立客户端复验业务和适用选证。管理程序不安装、拉起或停止 Caddy，说明部署检查的运行方式。
- [ ] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [08.05 恢复与重启证据](../spec.md#8-原子生效与回滚)，由 [T39](39-rollback-outcomes.md) 负责整项验收。
- **协作取证** [09.05 断电和应急](../spec.md#9-断线与独立重启)，由 [T37](37-offline-emergency-recovery.md) 负责整项验收。
- **协作取证** [09.06 补写与更新](../spec.md#9-断线与独立重启)，由 [T35](35-startup-repair-retry.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 10 批。可并行的同批票有 [T19](19-agent-ca-migration.md)、[T23](23-on-demand-diagnostics.md)、[T32](32-execution-permit.md)、[T38](38-automatic-rollback.md)、[T44](44-domain-reservations.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T35](35-startup-repair-retry.md)、[T36](36-startup-file-anomaly.md)、[T39](39-rollback-outcomes.md)、[T100](100-shared-ca-rollback.md)

## 规格与决策来源

- 规格　[4.2 命令和启动](../spec.md#42-命令和启动) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
