# 90: 在线一致性备份与密钥分开保管

**Status:** ready-for-agent

**Blocked by:** [T15 开启 Agent 入口与签发接入文件](15-enrollment-credentials.md)、[T25 保存首个 Host 与原请求查询](25-offline-host-commit.md)、[T60 临时证书材料加密上传与到期清理](60-staged-certificate-material.md)

**What to build:** 主控运行期间运维可以取得一致备份，按备份身份和所需密钥版本分别保管副本与配套密钥。

## 验收判据

- [ ] 有并发管理请求时从同一提交时点取得完整快照，记录来源、主控身份、时间、所需密钥版本及完整性依据。
- [ ] 对照账号授权、期望历史、加密材料、Agent 登记、执行、审计和处置等已持久化记录，不能混入晚一笔事务的局部内容。
- [ ] 排除初始密码文件、一次性交付明文、Agent 本机私钥、实例目录、自动私钥与 ACME 账户，配套密钥与备份分开。
- [ ] 交付可操作的备份、校验和分开保管说明。调度、异地保存、留期、恢复与副本到期销毁由运维负责，记录仍依赖的密钥。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [11.05 密钥和材料依赖](../spec.md#11-审计与灾难恢复)，由 [T92](92-material-retention.md) 负责整项验收。
- **协作取证** [11.06 落后备份](../spec.md#11-审计与灾难恢复)，由 [T104](104-disaster-drill.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 7 批。可并行的同批票有 [T16](16-agent-enrollment.md)、[T26](26-host-lifecycle.md)、[T27](27-authorized-takeover.md)、[T76](76-host-history.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T91](91-key-rotation.md)、[T93](93-restore-generation.md)

## 规格与决策来源

- 规格　[4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
