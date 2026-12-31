# 98: 三个关键批量场景双入口验收

**Status:** ready-for-agent

**Blocked by:** [T56 整批错误定位与换序幂等重送](56-batch-replay.md)、[T58 共享迁移、完整复制及级联删除](58-extension-migration.md)、[T73 同批消除跳转循环与域名交接](73-batch-redirect-handoff.md)、[T76 从 Host 追溯版本、操作与历史证据](76-host-history.md)

**What to build:** 从真实管理台和短期 Bearer 脚本独立复现三个典型批次，并从另一入口沿原请求核对最终现场和历史。

## 验收判据

- [ ] 按 05.06 从单删成环转批量修正，核对来源、两项风险、同名升级和后续业务 307，再换序复现。
- [ ] 按 05.11 通过前向引用把旧路径连接设置迁往新服务。验证权限拒绝、局部 ID、流式设置归属和真实新去向。
- [ ] 按 07.09 在 V11 已成功后丢响应并另存 V12，换序重送逐项找回原 ID。拒绝改义或更换动作标识，当前期望仍是 V12。
- [ ] 各分支重置初始状态，成功只新增一版一操作，拒绝无残留，原提交与重送审计分别可追。持续核对乙同名对象、现场与业务。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [07.10 双入口取证](../spec.md#7-配置变更与并发)　05.06、05.11 和 07.09 均从管理台和直接 API 分别复现。对照预览、对象与引用回读、版本、操作、实际加载与转发及脱敏审计。明确拒绝时只有相应拒绝记录，无部分成功、残留对象、新版本、操作或下发。有变化的成功批次只新增一个版本和一个变更操作，逐项结果可追溯，重送另记。甲的操作不改变乙的同名对象、版本和现场。
  - 协作票　[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T73](73-batch-redirect-handoff.md)、[T76](76-host-history.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 开发顺序

- 集成验收，建议第 16 批。可并行的同批票有 [T52](52-forwarding-attribution.md)、[T59](59-build-migration.md)、[T75](75-redirect-fragments.md)、[T80](80-instance-replacement.md)、[T87](87-audit-interruption.md)、[T92](92-material-retention.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
