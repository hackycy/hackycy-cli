# 48: 路径改写、查询与请求头处理

**Status:** ready-for-agent

**Blocked by:** [T47 方法、请求头条件与匹配试算](47-request-conditions.md)

**What to build:** 匹配到自定义路径后，用户可在预览核对唯一一次改写及发往后端的查询和请求头。

## 验收判据

- [ ] 支持去前缀、替换前缀、固定路径和正则捕获，去 /api 后自身及尾斜杠均转为 /。禁止改方法、重匹配或未声明占位符。
- [ ] 先改路径再设置或删除查询项，保留其他项顺序、原方法及正文。用重复查询、大小写与转义对照真实接收。
- [ ] 普通头可增改删，敏感头允许透传或删除，禁止固定凭据。Host 只用专用字段，Connection、Upgrade 和转发头由代理维护。
- [ ] 管理员设置可信代理范围，默认不信任来访转发头。HTTP 后端默认原 Host，HTTPS 目标按相应服务名称规则核验。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [05.15 跳转后按方法分流](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 13](../spec.md#配置提交与访问)　作为配置编辑者，我希望按路径、方法和请求头选择例外去向并预览改写，以便网页与 API 共用域名。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T37](37-offline-emergency-recovery.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)、[T84](84-environment-deletion.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T50](50-node-selection.md)、[T74](74-redirect-branches.md)、[T99](99-caddy-compatibility.md)

## 规格与决策来源

- 规格　[4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.10 反向代理](../spec.md#410-反向代理) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
