# 43: 提交、人工确认与下发时点撤权

**Status:** ready-for-agent

**Blocked by:** [T14 双订阅、权限刷新与迟到响应隔离](14-authorization-events.md)、[T40 手动重试与主动回滚](40-manual-retry-rollback.md)、[T41 禁用和重新启用环境](41-disable-environment.md)、[T42 同机切换管理路径与身份冲突](42-management-path-switch.md)

**What to build:** 用户能看清撤权发生在何时、哪些已保存或已下发的工作仍会继续，以及哪些人工意图需要重新确认。

## 验收判据

- [ ] 提交前失权拒绝且不建版，普通保存后撤权不撤销环境期望。分别标识提交人、确认人、撤权人和实际执行方。
- [ ] 接管、修复、手动重试及主动回滚在最后下发前复核。权限、绑定、Agent、路径、目标、现场、材料变化使相应确认失效。
- [ ] 恢复权限、启用、迟到回执不能复活失效确认，已失效的 V12 后保存 V13 仍须现任管理员核对最新目标。
- [ ] 本地交接或远端签发后失权先查结果，已执行的验证和必要恢复由控制面接续，每项写入仍重新核权。页面降权及断线后不得回填旧内容。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [02.03 撤权时点](../spec.md#2-用户与权限)　保存前撤权拒绝建版，普通保存后撤权保留版本。人工确认后、下发前撤权使确认失效。已下发才撤权则追查结果。分开核对提交人、确认人、撤权人和执行方。断线、切换环境或重新聚焦时重核权限，降权撤销编辑，失权清除页面数据，迟到响应不得回填。
  - 协作票　[T14](14-authorization-events.md)、[T25](25-offline-host-commit.md)、[T32](32-execution-permit.md)、[T40](40-manual-retry-rollback.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)
- **协作取证** [08.04 恢复异常与人工动作](../spec.md#8-原子生效与回滚)，由 [T103](103-recovery-failures.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 13 批。可并行的同批票有 [T35](35-startup-repair-retry.md)、[T47](47-request-conditions.md)、[T51](51-backend-health.md)、[T54](54-shared-backends.md)、[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)、[T79](79-unbind-rebind.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T103](103-recovery-failures.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
