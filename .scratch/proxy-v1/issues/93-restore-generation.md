# 93: 显式备份导入与主控恢复代次切换

**Status:** ready-for-agent

**Blocked by:** [T90 在线一致性备份与密钥分开保管](90-consistent-backup.md)

**What to build:** 运维显式导入一份可信主控备份后，系统进入新的恢复代次并冻结自动下发，普通重启和灾难恢复有可辨别的结果。

## 验收判据

- [ ] 导入前核对来源、完整性、主控身份及密钥配对，不直接覆盖在线目录。展示备份时点和可能丢失范围，恢复中断保留限制与进度。
- [ ] 切换恢复代次，旧密码、用户与 Agent 会话、接入凭据、许可、未执行确认、旧请求和版本条件均失效，不借旧 CA 恢复接入。
- [ ] 不重放待办或用旧观测解除暂停，保留已知未决事实并排查备份后可能发生的下发。同一显示编号跨代次不合并。
- [ ] 普通重启仍沿用可信恢复代次和有效信任。若所有本机记录共同回退且无外部依据，说明识别限制和无法核实的范围。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [07.05 事务与幂等](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [11.06 落后备份](../spec.md#11-审计与灾难恢复)，由 [T104](104-disaster-drill.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 8 批。可并行的同批票有 [T17](17-agent-activation.md)、[T28](28-unresolved-local-write.md)、[T29](29-runtime-verification.md)、[T53](53-host-batch.md)、[T69](69-redirect-input.md)、[T91](91-key-rotation.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T94](94-restore-authorization.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.7 用户 API](../spec.md#47-用户-api) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
