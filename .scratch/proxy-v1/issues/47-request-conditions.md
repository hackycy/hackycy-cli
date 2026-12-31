# 47: 方法、请求头条件与匹配试算

**Status:** ready-for-agent

**Blocked by:** [T46 自定义路径与无默认目标的反代](46-custom-paths.md)

**What to build:** 用户能按方法和普通请求头区分同一路径的例外去向，用无敏感临时样例试算命中原因。

## 验收判据

- [ ] 同类同路径按用户顺序检查附加条件，无条件规则排最后。路径、方法与所有头条件同时满足，方法集合任一可匹配。
- [ ] 允许普通业务头存在或精确值，拒绝敏感头按值匹配。按大小写规则拒绝完整重复，重叠可能性须预览确认。
- [ ] 由有权者试算已保存或拟议配置，显示 Host、匹配位置、理由和未命中回退。样例不得含正文、敏感头或真实流量。
- [ ] 用独立后端对照命中，预览本身无业务请求、不改实例，样例不进版本、日志、审计或幂等依据。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [05.15 跳转后按方法分流](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [05.16 未知条件与停止](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 13 批。可并行的同批票有 [T35](35-startup-repair-retry.md)、[T43](43-authorization-at-dispatch.md)、[T51](51-backend-health.md)、[T54](54-shared-backends.md)、[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)、[T79](79-unbind-rebind.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T48](48-forwarding-rewrite.md)

## 规格与决策来源

- 规格　[4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.10 反向代理](../spec.md#410-反向代理) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
