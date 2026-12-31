# 23: 本地即时诊断与反向管理隧道

**Status:** ready-for-agent

**Blocked by:** [T22 远端轮询、管理会话接替与失联](22-agent-polling.md)

**What to build:** 获权用户能明确发起本地或远端只读诊断，查看本次结果、原因和最近观测，正常浏览不建立隧道。

## 验收判据

- [ ] 三种角色均可通过 POST /diagnostics 受理并按 ID 查询。仅检查该实例本机管理端、运行版本和启动文件，本地直接执行。
- [ ] 远端经轮询请求 Agent 向同一入口独立 mTLS 回连，限时一次且绑定当前身份与会话。含轮询等待最多 15 秒，仅有人等待时在期限内按 1、2、4 秒等加抖动重试。
- [ ] 同环境可共用通道，建连和执行核权，返回前逐人复核。最后一次结束后空闲 60 秒关闭，失联或通道失权立即关闭。
- [ ] 超时或断线报告本次失败，恢复后有新需求才重开。不能转发任意端口、执行写入、确认变更结果、更新基线或解除暂停。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [04.02 通道和诊断](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 11](../spec.md#管理与接入)　作为只读者，我希望区分最近报到、诊断隧道、Caddy 可达性和转发状态，以便在证据过期时明确请求即时诊断。

## 开发顺序

- 功能开发，建议第 10 批。可并行的同批票有 [T19](19-agent-ca-migration.md)、[T31](31-independent-startup.md)、[T32](32-execution-permit.md)、[T38](38-automatic-rollback.md)、[T44](44-domain-reservations.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T85](85-redirect-privacy.md)、[T102](102-agent-resilience.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D03 远端接入调研](../../proxy-control-plane/issues/03-edge-evidence.md#answer) · [D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [远端接入调研](../../proxy-control-plane/research/edge-transport.md)仅作参考，轮询与隧道分别强制 mTLS。
