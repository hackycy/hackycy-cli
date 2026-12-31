# 52: 代理转发错误与观察期故障归因

**Status:** ready-for-agent

**Blocked by:** [T38 首次失败与整版自动回滚](38-automatic-rollback.md)、[T50 多节点与八种分配策略](50-node-selection.md)、[T51 主被动健康检查与逐位置观测](51-backend-health.md)

**What to build:** 观察期内可把真实代理错误关联到改动字段，单条路径满足全部条件时触发整版恢复，用户能区分后端业务错误与代理异常。

## 验收判据

- [ ] 按位置和节点映射证据，区分无节点 503、连接或 TLS 失败 502、响应超时 504、后端同码与来源未知，保留业务响应内容。
- [ ] 要求切换前 5 分钟内同位置可比成功或即时对照、60 秒内至少连续两次同类可比错误，并能定位本次具体字段或材料。
- [ ] 改变三项中任一项，单次异常、新路径无对照、后端自身错误、旧 WebSocket 断开不触发。另一位置成功不能抵消，升级只和同类新升级比较。
- [ ] 核对方法、改写、八种策略和健康观测在真实流量下一致。无请求标未验证，不为产品验证额外调用业务，观察完成后新故障只告警。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)　用方法和普通请求头区分同路径规则，重复条件拒绝，可能重叠时提示确认。对照请求匹配预览与后端记录，核对只改写一次、方法、正文、查询顺序、业务头、HTTP 与 HTTPS 后端的 Host、代理维护的转发头和后端 TLS。轮询、加权、随机、最少连接、Cookie 与各哈希策略仅选可用节点，URI 哈希取改写后地址。分别开启主动和被动健康检查，按默认阈值触发异常与恢复，逐路径观察。断开旧 WebSocket 后验证新连接可重新升级。
  - 协作票　[T04](04-management-endpoint-isolation.md)、[T05](05-forwarding-error-evidence.md)、[T45](45-http-websocket.md)、[T46](46-custom-paths.md)、[T47](47-request-conditions.md)、[T48](48-forwarding-rewrite.md)、[T49](49-backend-tls.md)、[T50](50-node-selection.md)、[T51](51-backend-health.md)
- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。
- **协作取证** [08.02 错误归因](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 16 批。可并行的同批票有 [T59](59-build-migration.md)、[T75](75-redirect-fragments.md)、[T80](80-instance-replacement.md)、[T87](87-audit-interruption.md)、[T92](92-material-retention.md)、[T98](98-batch-parity.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T100](100-shared-ca-rollback.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.10 反向代理](../spec.md#410-反向代理) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.2 完整判例](../spec.md#52-完整判例) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
