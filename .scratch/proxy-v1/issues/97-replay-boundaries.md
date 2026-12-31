# 97: 事务、期限与跨恢复代次重放验收

**Status:** ready-for-agent

**Blocked by:** [T40 手动重试与主动回滚](40-manual-retry-rollback.md)、[T56 整批错误定位与换序幂等重送](56-batch-replay.md)、[T96 恢复后逐环境核实与解冻](96-environment-unfreeze.md)

**What to build:** 用真实持久化和可控故障验证同一管理请求在并发、丢响应、重启及备份恢复后不会重复产生副作用。

## 验收判据

- [ ] 对同一 V10 分别在事务提交前、已提交未回执和结果未知时中断。比对对象、生成结果、待办、原请求、关联操作与审计，不明时先核实。
- [ ] 并发原样重送、V12 到达后重送 V11、换语义、普通重启及更换主控恢复代次分别验证。使用新会话也不能重放恢复前请求或版本条件。
- [ ] 覆盖预览 10 分钟、临时材料 30 分钟和实际去重截止时间的前一刻、恰好到点、到点后，核对清理、拒绝及不能因原记录缺失自动重做。
- [ ] 分别中断临时密码和接入文件的一次性交付，重送只能查结果，不泄露明文。核对脚本和浏览器错误定位以及 OpenAPI 3.1 的版本与恢复代次约定。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [07.05 事务与幂等](../spec.md#7-配置变更与并发)　在保存事务提交前、后及响应丢失时中断。逐项核对对象、版本、请求结果、待办及审计共同提交或共同失败。并发同键只提交一次。V11 响应丢失后另存 V12，原样重送仍关联 V11，当前期望仍为 V12。同键改内容、直接重试旧版为 `409`，新请求缺版本条件为 `428`，条件过旧为 `412`。普通重启保留去重关系，备份恢复后拒绝重放旧请求。
  - 协作票　[T06](06-storage-durability.md)、[T25](25-offline-host-commit.md)、[T40](40-manual-retry-rollback.md)、[T56](56-batch-replay.md)、[T93](93-restore-generation.md)、[T94](94-restore-authorization.md)、[T95](95-restore-agent-trust.md)、[T96](96-environment-unfreeze.md)
- [ ] **最终验收** [07.11 期限与一次性交付](../spec.md#7-配置变更与并发)　在 10 分钟预览、30 分钟临时材料和响应给出的去重截止时间前、到点、之后分别验证。预览失效须重新核对，临时材料限原上传者、原环境且未提交到期即清理。正常去重至少 24 小时，过期不自动新建操作。一次性交付响应丢失只能查结果，不能重取明文。用无效输入核对错误详情的字段位置和脱敏。
  - 协作票　[T11](11-user-administration.md)、[T15](15-enrollment-credentials.md)、[T25](25-offline-host-commit.md)、[T56](56-batch-replay.md)、[T60](60-staged-certificate-material.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 开发顺序

- 集成验收，建议第 21 批。可并行的同批票有 [T104](104-disaster-drill.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
