# 79: 离线解绑与重新接管

**Status:** ready-for-agent

**Blocked by:** [T26 Host 完整替换、启停和删除](26-host-lifecycle.md)、[T42 同机切换管理路径与身份冲突](42-management-path-switch.md)

**What to build:** 管理员可在原机离线时解除管理，保留环境继续编辑。以后重新绑定时重新核实接管资格和最新期望。

## 验收判据

- [ ] 立即撤销原路径及关联 Agent 接入，取消该绑定未下发任务，已下发的保留原身份继续追查，禁止旧身份更新当前现场。
- [ ] 保留环境 ID、授权、目标构建、历史、材料和可编辑期望，允许未绑定时保存和换证，管理员可重新选择已验证构建。
- [ ] 原机不停止转发、不清文件。展示最后版本、时间、未知范围、可能续期与持有材料风险，旧业务配置仍在时拒绝重新接管。
- [ ] 新绑定重新核身份、最新读回、实际构建和授权，产生新代次，应用最新期望后据读回建基线，普通重启不自动重绑。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [03.01 身份、生命周期和隔离](../spec.md#3-多环境隔离)，由 [T104](104-disaster-drill.md) 负责整项验收。
- **协作取证** [10.01 先撤旧再启新](../spec.md#10-换机与旧机处置)，由 [T80](80-instance-replacement.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 35](../spec.md#故障恢复与追溯)　作为环境管理员，我希望分别禁用、启用、解绑和更换实例，以便管理维护窗口和设备生命周期。

## 开发顺序

- 功能开发，建议第 13 批。可并行的同批票有 [T35](35-startup-repair-retry.md)、[T43](43-authorization-at-dispatch.md)、[T47](47-request-conditions.md)、[T51](51-backend-health.md)、[T54](54-shared-backends.md)、[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T80](80-instance-replacement.md)、[T84](84-environment-deletion.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
