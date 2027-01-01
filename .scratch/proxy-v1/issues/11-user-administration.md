# 11: 用户管理与最后管理员保护

**Status:** done

**Blocked by:** [T10 浏览器与脚本登录、强制改密和退出](10-user-sessions.md)

**What to build:** 总控管理员可维护本地账号、管理总控权限和强制下线，并始终保有至少一位可用的总控管理员。

## 验证结果

[复现步骤与判定](../evidence/11-user-administration.md) · [专项记录](../evidence/11-user-administration.txt) · [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml) · [主控说明](../../../pkg/cmd/proxy/server/README.md)

已在 macOS arm64 验证双入口、并发保护、一次性交付、按环境留痕和审计中断恢复。环境成员与角色矩阵由 T13 汇总。

## 验收判据

- [x] 管理台和 API 支持新建、重置、禁用、删除、授予和撤销总控身份，只有创建或重置当次响应交付临时密码，重送不重显。
- [x] 重置、禁用、删除及总控身份变化立即撤销全部会话。强制下线和用户退出分别留痕。
- [x] 并发禁用、删除或降级时按提交结果检查最后一位可用总控，拒绝导致无人可用的请求并留下拒绝依据。
- [x] 删除后原 ID 的授权失效，同名新建无旧权限和历史归属。全局动作对已存在环境的影响按范围分别记录。
- [x] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [x] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [02.02 角色与最后管理员](../spec.md#2-用户与权限)，由 [T13](13-environment-roles.md) 负责整项验收。
- **协作取证** [07.11 期限与一次性交付](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [11.03 四种身份](../spec.md#11-审计与灾难恢复)，由 [T86](86-audit-visibility.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 4](../spec.md#管理与接入)　作为总控管理员，我希望创建用户和环境、分配总控权限并强制下线，以便及时调整全局访问范围。

## 开发顺序

- 功能开发，建议第 4 批。可并行的同批票有 [T12](12-environment-workspace.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T13](13-environment-roles.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.7 用户 API](../spec.md#47-用户-api) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
