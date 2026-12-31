# 63: 共享已有证书换版与失败恢复

**Status:** ready-for-agent

**Blocked by:** [T38 首次失败与整版自动回滚](38-automatic-rollback.md)、[T62 本机选证与入口验证分列](62-endpoint-verification.md)

**What to build:** 管理员在共享已有证书换版前看清全部影响，提交后逐域名查验实际选证，发现切换错误时恢复整份配置。

## 验收判据

- [ ] 预览使用同一资源的所有 Host、域名及停用项，按全部声明重验有效性与覆盖，确认范围或材料改变时重新核对。
- [ ] 成功保持资源 ID 和 Host 引用，生成新的材料版本及独立受限文件引用，禁止在原路径偷换文件，失败保留旧可用材料。
- [ ] 停用项核对依赖和覆盖，在用域名逐一新握手。复核确认本次导致一处选旧或选错时立即整版恢复。
- [ ] 部署被拒、已实际切换失败及尚未下发分别显示，历史材料缺失或失效阻止拼装恢复，审计与日志无私钥。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.06 换证与信任过渡](../spec.md#6-https-与信任管理)，由 [T68](68-remote-certificate-repair.md) 负责整项验收。
- **协作取证** [07.12 漂移与确认失效](../spec.md#7-配置变更与并发)，由 [T78](78-drift-recovery.md) 负责整项验收。
- **协作取证** [08.03 四种 HTTPS 结果](../spec.md#8-原子生效与回滚)，由 [T67](67-https-rollback.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 13 批。可并行的同批票有 [T35](35-startup-repair-retry.md)、[T43](43-authorization-at-dispatch.md)、[T47](47-request-conditions.md)、[T51](51-backend-health.md)、[T54](54-shared-backends.md)、[T65](65-automatic-https.md)、[T79](79-unbind-rebind.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T67](67-https-rollback.md)、[T68](68-remote-certificate-repair.md)、[T78](78-drift-recovery.md)

## 规格与决策来源

- 规格　[4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
