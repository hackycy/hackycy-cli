# 60: 临时证书材料加密上传与到期清理

**Status:** ready-for-agent

**Blocked by:** [T13 环境成员及三种环境角色](13-environment-roles.md)

**What to build:** 环境管理员可为当前环境临时上传证书材料，获得用于核对的临时 ID 和公开摘要，不直接改变正式版本。

## 验收判据

- [ ] 已有证书只接收 PEM 链与配套未加密私钥，验证格式、匹配、用途和有效期。后端信任 CA 只收公共 CA 证书集合，允许私有 CA 并提示信任前提。
- [ ] 按环境、材料及版本保护，主密钥与数据库分离。响应只含临时 ID、可披露指纹、域名、有效期和截止时间，任何响应不回显上传私钥。
- [ ] 仅原环境仍有权的原上传者可引用，其他身份或跨环境访问拒绝，错误、事件、日志及审计无材料明文。
- [ ] 暂存满 30 分钟即失效并清除未提交材料，过期重新上传核对。预览不延长有效期，正式提交成功后的原请求按去重结果查询。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [06.01 离线筛选与覆盖](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.06 换证与信任过渡](../spec.md#6-https-与信任管理)，由 [T68](68-remote-certificate-repair.md) 负责整项验收。
- **协作取证** [07.11 期限与一次性交付](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [11.05 密钥和材料依赖](../spec.md#11-审计与灾难恢复)，由 [T92](92-material-retention.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 6 批。可并行的同批票有 [T14](14-authorization-events.md)、[T15](15-enrollment-credentials.md)、[T21](21-local-observations.md)、[T25](25-offline-host-commit.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T61](61-existing-certificate.md)、[T64](64-backend-trust-ca.md)、[T90](90-consistent-backup.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.7 用户 API](../spec.md#47-用户-api) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
