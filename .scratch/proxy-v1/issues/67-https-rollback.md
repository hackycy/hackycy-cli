# 67: 四种 HTTPS 运行与回滚结果

**Status:** ready-for-agent

**Blocked by:** [T63 共享已有证书换版与失败恢复](63-certificate-replacement.md)、[T65 自动 HTTPS 离线筛选与首次签发](65-automatic-https.md)

**What to build:** 管理员通过四组 HTTPS 切换看清哪些结果需要等待、恢复或仅报告入口异常，避免把签发等待误判成变更失败。

## 验收判据

- [ ] 新自动域名首次等待或部分失败时，核实自动管理和本机证据后独立告警或等待，不因此阻止最后可用版本。
- [ ] 原来可用且仍需 HTTPS 的域名改自动申请，观察满 60 秒再新握手，证实本次切换持续造成中断才回滚。
- [ ] 共享已有证书换版，任一在用域名复核确认本次切换导致选错证，立即恢复同绑定最后可用整版。
- [ ] 本机选证正确但入口旧机、不可达或检查端不信任，只报告入口异常或未验证，不回滚。缺本机必查证据时不能冒报成功。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [08.03 四种 HTTPS 结果](../spec.md#8-原子生效与回滚)　分开复现四种 HTTPS 结果。新增域名等待签发本身不触发回滚。原本可用域名改为自动申请后未签出，观察满 60 秒，用新握手确认本次切换持续造成 HTTPS 不可用才回滚。共享已有证书换版后，任一在用域名复核确认因本次变更选错证书，立即整版恢复。若本机正确但入口仍指旧机、不可达或检查端不信任，只报告入口异常或未验证。
  - 协作票　[T38](38-automatic-rollback.md)、[T62](62-endpoint-verification.md)、[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [08.02 错误归因](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [08.04 恢复异常与人工动作](../spec.md#8-原子生效与回滚)，由 [T103](103-recovery-failures.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T37](37-offline-emergency-recovery.md)、[T48](48-forwarding-rewrite.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T66](66-acme-renewal.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)、[T84](84-environment-deletion.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T100](100-shared-ca-rollback.md)、[T103](103-recovery-failures.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
