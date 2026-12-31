# 55: 批内临时引用与服务删除

**Status:** ready-for-agent

**Blocked by:** [T54 显式共享、修改与改回独立地址](54-shared-backends.md)

**What to build:** 用户能在一个批次先引用随后创建的共享服务，或在解除最后一处配置引用后明确删除服务。

## 验收判据

- [ ] 补齐 createSharedService 和 deleteSharedService。先识别写入范围再解析 serviceRef，仅允许指向本批创建或 shareTarget 的 actionId，回读只有正式 ID。
- [ ] 内嵌、serviceId、serviceRef 三选一。拒绝引用缺失、错类型、同对象多写或 shareTarget 后同批再写来源，不能使用跨环境同名资源。
- [ ] 新服务至少一处配置引用，只有停用引用也合法。任何配置引用阻止删除，生效引用阻止停用服务或最后启用节点，启用时复查。
- [ ] 同批解除最后引用后分别验证保留和显式删除。混合新建、替换、删除及换序均按最终状态提交，引用改变须重新确认。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.10 显式复用](../spec.md#5-host-与请求转发)　两处填同一地址，改一处不影响另一处。再让两个 Host 显式复用服务。改为独立地址仅建一版，更新共享项列出停用引用，引用变化须重新确认。仍有配置引用不可删除，有生效引用不可停用最后节点。改名保持 ID 和引用。提交失败无残留。
  - 协作票　[T46](46-custom-paths.md)、[T53](53-host-batch.md)、[T54](54-shared-backends.md)
- [ ] **最终验收** [07.07 混合增删与引用](../spec.md#7-配置变更与并发)　同批删除旧 Host、创建接手同一域名的新 Host 并完整替换另一 Host。核对新旧 ID、未列对象保持原设置、停用仍占域名。新服务只有停用项引用时允许创建，无引用时拒绝。删除服务时保留一条停用路径引用应拒绝，解除最后一处配置引用后分别测保留和显式删除。验证 `shareTarget` 生成的服务可被同批其他 Host 引用，同批再写来源 Host 应拒绝。
  - 协作票　[T26](26-host-lifecycle.md)、[T53](53-host-batch.md)、[T54](54-shared-backends.md)
- **协作取证** [05.11 共享服务与权限](../spec.md#5-host-与请求转发)，由 [T58](58-extension-migration.md) 负责整项验收。
- **协作取证** [07.08 整批校验](../spec.md#7-配置变更与并发)，由 [T56](56-batch-replay.md) 负责整项验收。
- **协作取证** [07.09 响应丢失后换序重送](../spec.md#7-配置变更与并发)，由 [T56](56-batch-replay.md) 负责整项验收。

## 对应用户故事

- [故事 15](../spec.md#配置提交与访问)　作为配置编辑者，我希望显式复用共享后端服务或只将当前路径改为独立地址，以便控制影响范围。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T37](37-offline-emergency-recovery.md)、[T48](48-forwarding-rewrite.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)、[T84](84-environment-deletion.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T56](56-batch-replay.md)、[T58](58-extension-migration.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
