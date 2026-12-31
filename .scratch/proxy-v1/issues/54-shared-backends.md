# 54: 显式共享、修改与改回独立地址

**Status:** ready-for-agent

**Blocked by:** [T46 自定义路径与无默认目标的反代](46-custom-paths.md)、[T53 多 Host 清单与原子提交](53-host-batch.md)

**What to build:** 用户可将已有内嵌目标命名为共享后端服务，跨 Host 复用或只把一个位置改回独立地址。

## 验收判据

- [ ] 两处相同地址分别修改互不影响。显式 shareTarget 才建立服务，标明来源 Host 和默认位置或 pathId，返回正式服务 ID。
- [ ] 通过当前环境选项选用 serviceId 时整体替换目标，拒绝夹带地址与策略。普通 Host 更新不能隐式改服务，独立地址只改变当前引用。
- [ ] updateSharedService 展示前后全部配置引用及生效引用，含停用项，按服务逐项确认。改名保留服务 ID 和已有引用。
- [ ] 在真实请求中复核两个使用位置和独立地址的去向，失败无额外服务、部分对象或残留版本。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [03.01 身份、生命周期和隔离](../spec.md#3-多环境隔离)，由 [T104](104-disaster-drill.md) 负责整项验收。
- **协作取证** [05.10 显式复用](../spec.md#5-host-与请求转发)，由 [T55](55-batch-service-references.md) 负责整项验收。
- **协作取证** [05.11 共享服务与权限](../spec.md#5-host-与请求转发)，由 [T58](58-extension-migration.md) 负责整项验收。
- **协作取证** [07.07 混合增删与引用](../spec.md#7-配置变更与并发)，由 [T55](55-batch-service-references.md) 负责整项验收。
- **协作取证** [07.08 整批校验](../spec.md#7-配置变更与并发)，由 [T56](56-batch-replay.md) 负责整项验收。
- **协作取证** [07.09 响应丢失后换序重送](../spec.md#7-配置变更与并发)，由 [T56](56-batch-replay.md) 负责整项验收。
- **协作取证** [07.13 版本等效与收敛](../spec.md#7-配置变更与并发)，由 [T77](77-revision-equivalence.md) 负责整项验收。
- **协作取证** [11.03 四种身份](../spec.md#11-审计与灾难恢复)，由 [T86](86-audit-visibility.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 13 批。可并行的同批票有 [T35](35-startup-repair-retry.md)、[T43](43-authorization-at-dispatch.md)、[T47](47-request-conditions.md)、[T51](51-backend-health.md)、[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)、[T79](79-unbind-rebind.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T77](77-revision-equivalence.md)、[T86](86-audit-visibility.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
