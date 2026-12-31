# 103: 恢复异常、人工动作与撤权组合验收

**Status:** ready-for-agent

**Blocked by:** [T39 回滚受阻、回执丢失与恢复证据](39-rollback-outcomes.md)、[T43 提交、人工确认与下发时点撤权](43-authorization-at-dispatch.md)、[T67 四种 HTTPS 运行与回滚结果](67-https-rollback.md)、[T78 配置漂移与多项暂停分别修复](78-drift-recovery.md)、[T87 审计中断时的保存、下发与恢复](87-audit-interruption.md)

**What to build:** 在同一可复现的失败基线上逐次改变依赖、授权或现场条件，验证恢复操作受阻、失效及再次确认的行为。

## 验收判据

- [ ] 分支隔离地复现依赖失效、恢复前 412、加载被拒、丢回执、无法核权和审计中断，核查处于等待、受阻、失败或待核实的依据。
- [ ] 分别令已恢复目标与正常旧版重启产生相同读回，确认不会重复恢复、递归回滚或从旧回执推断成功。
- [ ] 原样材料重传、仅改显示名及只换生成器不能绕过停推。新手动重试沿用当前版本，主动回滚建立新期望，不影响其他环境。
- [ ] 在人工确认后撤权或变更现场，随后普通保存新版，旧确认不复活，现任管理员须确认最新目标。核实操作、审计和当前可用动作一致。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [08.04 恢复异常与人工动作](../spec.md#8-原子生效与回滚)　在恢复前使旧证书失效、条件写入发生 `412`、加载被拒、回执丢失。分别验证恢复受阻、停写重读、失败不递归及先核实不重复写。失联不能核权时等待。原样重传失败材料、只改名均不能绕过停推。手动重试只针对当前期望，另建操作不建版。主动回滚以历史内容建新版本，确认失效后再保存新版仍须现任管理员确认。
  - 协作票　[T39](39-rollback-outcomes.md)、[T40](40-manual-retry-rollback.md)、[T43](43-authorization-at-dispatch.md)、[T67](67-https-rollback.md)、[T78](78-drift-recovery.md)、[T87](87-audit-interruption.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 开发顺序

- 集成验收，建议第 17 批。可并行的同批票有 [T81](81-traffic-cutover.md)、[T82](82-former-instance-materials.md)、[T85](85-redirect-privacy.md)、[T88](88-emergency-access-restriction.md)、[T99](99-caddy-compatibility.md)、[T100](100-shared-ca-rollback.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
