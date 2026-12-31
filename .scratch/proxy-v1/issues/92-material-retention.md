# 92: 运行与恢复依赖下的材料清理

**Status:** ready-for-agent

**Blocked by:** [T35 启动材料补写与正常断电恢复](35-startup-repair-retry.md)、[T68 远端材料交付与证书文件异常修复](68-remote-certificate-repair.md)、[T91 主密钥与环境数据密钥轮换](91-key-rotation.md)

**What to build:** 运维能核实哪些材料仍被当前运行、重启、应急或恢复工作依赖，只有全部解除后才可清理。

## 验收判据

- [ ] 制造运行 V12、当前启动 V11、上一套 V10 各用不同材料，逐套复核文件、版本、指纹和使用者，三套同时保留。
- [ ] 主控核查在用资源、期望、执行及恢复依赖，实例另查准备中任务、未决写入、待回滚与补写，分别解除且不得提前删除。
- [ ] 无法排除送达时保留原绑定、交付尝试、临时文件与已知副本证据。在线清理不推定旧机和备份已清除。
- [ ] 材料清理后仍可查询保留的业务历史。缺件、过期、已知吊销和构建不兼容分别提示不可恢复，禁止拼装。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- [ ] **最终验收** [11.05 密钥和材料依赖](../spec.md#11-审计与灾难恢复)　中断主密钥和环境数据密钥轮换，按已登记版本续办，配套密钥不符则阻断对应解密和写入。让运行、当前启动及上一份恢复材料引用不同文件，逐项解除依赖，确认无提前清理。
  - 协作票　[T35](35-startup-repair-retry.md)、[T60](60-staged-certificate-material.md)、[T68](68-remote-certificate-repair.md)、[T90](90-consistent-backup.md)、[T91](91-key-rotation.md)

## 对应用户故事

- [故事 41](../spec.md#故障恢复与追溯)　作为主机运维人员，我希望能一致备份主控、分开保护配套密钥并续办中断的轮换，以便恢复时能核实材料归属。

## 开发顺序

- 功能开发，建议第 16 批。可并行的同批票有 [T52](52-forwarding-attribution.md)、[T59](59-build-migration.md)、[T75](75-redirect-fragments.md)、[T80](80-instance-replacement.md)、[T87](87-audit-interruption.md)、[T98](98-batch-parity.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
