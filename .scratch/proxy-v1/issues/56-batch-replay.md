# 56: 整批错误定位与换序幂等重送

**Status:** ready-for-agent

**Blocked by:** [T55 批内临时引用与服务删除](55-batch-service-references.md)

**What to build:** 并发编辑或批次响应丢失时，用户能定位所有可披露问题，找回原结果和逐项正式身份，不重复创建和下发。

## 验收判据

- [ ] 重复 actionId 以原始下标区分，跨动作冲突列双方。独立校验错误一次给出动作、字段、原因和建议，不泄露内部生成位置。
- [ ] 确认绑定实际语义、操作者、环境、版本、依赖与影响，使用 previewId 和 confirmedWarnings。期限 10 分钟，版本过旧 412，同版依据变化或过期 409。
- [ ] 原条件、键和确认在 V11 成功丢响应后换序重送，即使 V12 已提交仍按 actionId 找回 V11 原请求、版本、对象和同一操作。
- [ ] 仅动作换序不改变结果，同键更换动作 ID、内容或有意义的路径顺序 409。全等价 200，不建版、不重载，原请求及重送分别留痕。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [07.08 整批校验](../spec.md#7-配置变更与并发)　分别构造重复 `actionId`、同一对象多次写入、临时引用缺失或类型错误、`serviceId` 与 `serviceRef` 混填、两项域名冲突和无法编译的业务字段。核对 `422`、动作标识、原始下标和全部可披露的独立错误。预览后他人新增引用并保存，原条件提交返回 `412`。版本未变但确认过期返回 `409`。仅对动作换序不使确认失效。所有项均等价时返回 `200`，不建版。
  - 协作票　[T53](53-host-batch.md)、[T54](54-shared-backends.md)、[T55](55-batch-service-references.md)
- [ ] **最终验收** [07.09 响应丢失后换序重送](../spec.md#7-配置变更与并发)　甲从 V10 用一个 `If-Match` 和一个 `Idempotency-Key` 提交包含新服务和多个 Host 的批次。V11 已提交但响应丢失，他人随后保存 V12。原调用方在去重期限内保留原条件、确认和各 `actionId`，交换动作顺序重送。按标识核对 V11 的原请求、各项结果、正式对象 ID 和同一个变更操作，当前期望仍是 V12。重送不重复下发。同键改动作标识、实际内容或有业务含义的路径顺序均返回 `409`。
  - 协作票　[T25](25-offline-host-commit.md)、[T53](53-host-batch.md)、[T54](54-shared-backends.md)、[T55](55-batch-service-references.md)
- **协作取证** [07.01 完整网址与摘要](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.02 比较真实变化](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.03 拒绝与定位](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.05 事务与幂等](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [07.10 双入口取证](../spec.md#7-配置变更与并发)，由 [T98](98-batch-parity.md) 负责整项验收。
- **协作取证** [07.11 期限与一次性交付](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

## 对应用户故事

- [故事 27](../spec.md#配置提交与访问)　作为协作编辑的用户，我希望发现过时版本、确认失效和所有可定位的错误，以免静默覆盖他人的修改。
- [故事 28](../spec.md#配置提交与访问)　作为脚本调用者，我希望响应丢失后找回原请求和每项正式 ID，以免重复创建或下发。

## 开发顺序

- 功能开发，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T85](85-redirect-privacy.md)、[T97](97-replay-boundaries.md)、[T98](98-batch-parity.md)

## 规格与决策来源

- 规格　[4.7 用户 API](../spec.md#47-用户-api) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
