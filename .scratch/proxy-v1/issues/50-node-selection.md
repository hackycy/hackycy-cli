# 50: 多节点与八种分配策略

**Status:** ready-for-agent

**Blocked by:** [T48 路径改写、查询与请求头处理](48-forwarding-rewrite.md)、[T49 HTTPS 后端与服务名称验证](49-backend-tls.md)

**What to build:** 编辑者可在转发目标内选择一种多节点分配策略，停用或不可用节点不接收新请求。

## 验收判据

- [ ] 单节点无须策略，多节点默认轮询，实测随机、最少连接、加权轮询。启用节点权重为正整数，默认 1，权重与节点对应。
- [ ] Cookie 保持使用独立名称，首次随机，原节点不可用重新选择并更新 Cookie。客户端 IP 哈希依据可信代理判断。
- [ ] 普通请求头哈希在头缺失或空时随机选可用节点，拒绝敏感头，URI 哈希使用改写后的路径和查询。
- [ ] 用节点标识、并发连接和改写前后样例验证八种策略。节点变化可重分配，默认不重试已经发出的请求。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [08.02 错误归因](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 15 批。可并行的同批票有 [T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T52](52-forwarding-attribution.md)

## 规格与决策来源

- 规格　[4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.10 反向代理](../spec.md#410-反向代理) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
