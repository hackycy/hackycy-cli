# 91: 主密钥与环境数据密钥轮换

**Status:** ready-for-agent

**Blocked by:** [T90 在线一致性备份与密钥分开保管](90-consistent-backup.md)

**What to build:** 运维可分别轮换 proxy 主密钥和环境数据密钥，轮换中断后能按逐项进度恢复，旧备份仍有配套密钥依据。

## 验收判据

- [ ] 主密钥与 Fork、CM 及数据库分开，按环境隔离数据密钥，专用 CA 私钥单独保护。主密钥和数据密钥分别标识版本。
- [ ] 新密钥先准备，逐项重新保护和验证后才切换，完成前保留原材料。分别在准备、处理部分数据、切换时中断并按已记版本续办。
- [ ] 密钥丢失、损坏或不匹配时只阻断受影响解密和写入，提示恢复配套版本，禁止自动生成替代。
- [ ] 验证轮换前后业务材料和独立 CA 的归属，仍被在用数据或保留备份依赖的密钥不提前丢弃，记录不暴露密钥明文。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [11.05 密钥和材料依赖](../spec.md#11-审计与灾难恢复)，由 [T92](92-material-retention.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 8 批。可并行的同批票有 [T17](17-agent-activation.md)、[T28](28-unresolved-local-write.md)、[T29](29-runtime-verification.md)、[T53](53-host-batch.md)、[T69](69-redirect-input.md)、[T93](93-restore-generation.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T92](92-material-retention.md)

## 规格与决策来源

- 规格　[4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
