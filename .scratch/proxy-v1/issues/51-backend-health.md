# 51: 主被动健康检查与逐位置观测

**Status:** ready-for-agent

**Blocked by:** [T05 Caddy 转发错误与单路径归因验证](05-forwarding-error-evidence.md)、[T49 HTTPS 后端与服务名称验证](49-backend-tls.md)

**What to build:** 用户能独立配置主动和被动检查，并按 Host 转发位置及节点判断哪些节点当前可以接收新请求。

## 验收判据

- [ ] 两种检查独立且默认关闭。主动默认 /health、间隔 30 秒、超时 5 秒，连续失败 3 次异常、成功 2 次恢复，可调整检查路径。
- [ ] 被动在 30 秒内累计 3 次连接或传输失败判异常。后端同码业务响应不能直接计为代理错误。
- [ ] 按默认位置、路径与节点分别展示启停、主被动状态、最近检查时间和未知范围，允许共享策略的各位置短暂不同。
- [ ] 主动探测也核实实际管理端点隔离。用独立请求验证异常、无可用节点 503 和恢复分配，不因健康未知禁止离线保存。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [05.18 受限扩展与隔离](../spec.md#5-host-与请求转发)，由 [T59](59-build-migration.md) 负责整项验收。
- **协作取证** [08.02 错误归因](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 16](../spec.md#配置提交与访问)　作为配置编辑者，我希望选择节点分配策略并查看各路径的健康观测，以便辨认单条路径的故障。

## 开发顺序

- 功能开发，建议第 13 批。可并行的同批票有 [T35](35-startup-repair-retry.md)、[T43](43-authorization-at-dispatch.md)、[T47](47-request-conditions.md)、[T54](54-shared-backends.md)、[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)、[T79](79-unbind-rebind.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T52](52-forwarding-attribution.md)、[T59](59-build-migration.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.10 反向代理](../spec.md#410-反向代理) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
