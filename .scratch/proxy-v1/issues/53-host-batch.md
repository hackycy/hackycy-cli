# 53: 多 Host 清单与原子提交

**Status:** ready-for-agent

**Blocked by:** [T26 Host 完整替换、启停和删除](26-host-lifecycle.md)

**What to build:** 用户可以从 Hosts 进入批量清单，也可把单项冲突和未保存输入带入清单，一次完成多个 Host 的创建、替换与删除。

## 验收判据

- [ ] 复用 A 单页表单，支持 createHost、replaceHost、deleteHost。清单只留当前页，撤下动作不删除已保存对象，未列对象保持原状。
- [ ] POST /hosts/batch/preview 与 POST /hosts/batch 使用同一环境、一个条件及一个幂等键。每动作有唯一 actionId，每个已有对象最多写一次。
- [ ] 按最终状态允许同批释放并接手域名，停用仍占用，同名新建使用新 ID。保留路径局部身份，列出级联移除和间接受影响对象。
- [ ] 全部变化共同提交一个版本和一个操作，返回逐项正式 ID、创建、修改、删除或无变化。明确拒绝整批未保存，连接中断标待核实。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.06 同批删除与修正跳转](../spec.md#5-host-与请求转发)，由 [T73](73-batch-redirect-handoff.md) 负责整项验收。
- **协作取证** [05.10 显式复用](../spec.md#5-host-与请求转发)，由 [T55](55-batch-service-references.md) 负责整项验收。
- **协作取证** [07.06 最终状态查环](../spec.md#7-配置变更与并发)，由 [T73](73-batch-redirect-handoff.md) 负责整项验收。
- **协作取证** [07.07 混合增删与引用](../spec.md#7-配置变更与并发)，由 [T55](55-batch-service-references.md) 负责整项验收。
- **协作取证** [07.08 整批校验](../spec.md#7-配置变更与并发)，由 [T56](56-batch-replay.md) 负责整项验收。
- **协作取证** [07.09 响应丢失后换序重送](../spec.md#7-配置变更与并发)，由 [T56](56-batch-replay.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 8 批。可并行的同批票有 [T17](17-agent-activation.md)、[T28](28-unresolved-local-write.md)、[T29](29-runtime-verification.md)、[T69](69-redirect-input.md)、[T91](91-key-rotation.md)、[T93](93-restore-generation.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T54](54-shared-backends.md)、[T73](73-batch-redirect-handoff.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [管理台交互原型](../../proxy-control-plane/prototype/console.html)仅参考 A 单页表单，演示数据不作产品验收依据。
