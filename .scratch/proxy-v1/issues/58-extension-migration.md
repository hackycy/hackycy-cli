# 58: 共享迁移、完整复制及级联删除

**Status:** ready-for-agent

**Blocked by:** [T55 批内临时引用与服务删除](55-batch-service-references.md)、[T57 管理员受限原生字段与生成结果](57-restricted-native-options.md)

**What to build:** 管理员能在改域名并把路径转为共享时保留受限连接设置。复制或删除时用户可逐项核对扩展去留。

## 验收判据

- [ ] 配置编辑者复制为独立时仅复制结构化设置，显示省略位置和影响。管理员完整复制、迁移或级联删除须确认，不暗改原对象。
- [ ] 已有受限连接设置的 shareTarget 由管理员确认。使用 migrateExtensionsFrom 时按变更前快照取来源，同批完整替换后原位置必须引用新服务。
- [ ] 通过前向 serviceRef 同时改域名与迁移 /api，保持原 Host、pathId，连接设置随服务迁移，流式设置仍在原路径，验证新域名默认及例外去向。
- [ ] 编辑者迁移 403。原路径同名重建、原位置未引用、夹带原生字段或其他项编译失败均整批拒绝，不静默丢扩展。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.11 共享服务与权限](../spec.md#5-host-与请求转发)　另在没有通配符的甲环境中，将 `app.example.com` 改名为 `portal.example.com`，用 `createSharedService` 和 `replaceHost` 将 `/api` 的内嵌目标转为共享服务。先列使用 `serviceRef` 的动作，再列创建动作。指定 `migrateExtensionsFrom` 迁移受限连接设置，配置编辑者提交返回 `403`。管理员预览全部新引用，确认后核对 Host 和路径原 ID、新服务正式 ID、连接设置随服务迁移、流式设置仍归原路径，新域名的默认去向与 `/api` 转发均符合预览。另测原路径被同名重建、原位置未改指新服务和另一项编译失败，均整批拒绝。未指定迁移时不得静默删除扩展。
  - 协作票　[T54](54-shared-backends.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)
- **协作取证** [05.18 受限扩展与隔离](../spec.md#5-host-与请求转发)，由 [T59](59-build-migration.md) 负责整项验收。
- **协作取证** [07.10 双入口取证](../spec.md#7-配置变更与并发)，由 [T98](98-batch-parity.md) 负责整项验收。

## 对应用户故事

- [故事 22](../spec.md#配置提交与访问)　作为环境管理员，我希望受限原生配置有独立的维护入口，以便核对复制、迁移或删除时会影响的设置。

## 开发顺序

- 功能开发，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T59](59-build-migration.md)、[T98](98-batch-parity.md)

## 规格与决策来源

- 规格　[4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
