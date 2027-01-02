# 14: 双订阅、权限刷新与迟到响应隔离

**Status:** done

**Blocked by:** [T13 环境成员及三种环境角色](13-environment-roles.md)

**What to build:** 用户在浏览器收到权限或环境变化、重新聚焦或恢复连接后看到当前获权状态。脚本无需依赖事件流也可查询同一结果。

## 验证结果

[复现与判定](../evidence/14-authorization-events.md) · [专项记录](../evidence/14-authorization-events.txt) · [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml) · [主控说明](../../../pkg/cmd/proxy/server/README.md)

在 macOS arm64 上核对双订阅事件契约、丢失/重复/迟到/断线处理、降权与失权清理、迟到响应隔离、会话时限和审计中断，确认浏览器与直接 API 结果一致且脚本可独立轮询。

## 验收判据

- [x] 全局 /me/events 和环境 /events 仅含事件类型、事件 ID 和准许披露的关联标识，服务关闭时释放订阅。
- [x] 模拟丢失、重复、迟到通知和断线。断线暂停交互，恢复、收到通知或聚焦后重新查询权限与状态，不要求重放或重复提交。
- [x] 降为只读立即移除编辑、确认及超权数据，完全失权停止对应订阅并清空页面，其他环境保持可用，旧权限响应不回填。
- [x] 对照浏览器同源校验与 Bearer 会话，订阅、轮询和自动重连不延长空闲或绝对期限，支持独立轮询。
- [x] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [x] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- [x] **最终验收** [02.01 登录与时限](../spec.md#2-用户与权限)　测试非回环监听缺少有效 HTTPS 时拒启，核对浏览器登录和写请求的同源与防跨站校验。初始密码仅允许改密或退出。分别跨过空闲 2 小时和累计 24 小时，后台查询、订阅和自动重连均不续期。
  - 协作票　[T07](07-proxy-server-command.md)、[T09](09-initial-administrator.md)、[T10](10-user-sessions.md)
- [x] **最终验收** [02.04 通知丢失与重连](../spec.md#2-用户与权限)　同时订阅全局 `/me/events` 与甲的 `/events`，分别丢弃、重复和延迟发送通知。收到通知、重连或重新聚焦时重查权限与完整状态，重复通知不重复提交，丢失通知后无需依赖事件重放。失去甲的访问权后停止甲的订阅并清除甲的数据，保留仍获权的乙。检查通知仅含必要的事件类型、事件 ID 和可披露的关联标识。
  - 协作票　[T10](10-user-sessions.md)、[T12](12-environment-workspace.md)、[T13](13-environment-roles.md)
- **协作取证** [02.03 撤权时点](../spec.md#2-用户与权限)，由 [T43](43-authorization-at-dispatch.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [12.02 浏览器](../spec.md#12-cli-与-web-兼容性)，由 [T106](106-browser-acceptance.md) 负责整项验收。

## 对应用户故事

- [故事 6](../spec.md#管理与接入)　作为用户，我希望从深链接和不同标签页回到各自有权访问的环境，以免同名 Host 或迟到响应造成误操作。

## 开发顺序

- 功能开发，建议第 6 批。可并行的同批票有 [T15](15-enrollment-credentials.md)、[T21](21-local-observations.md)、[T25](25-offline-host-commit.md)、[T60](60-staged-certificate-material.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T43](43-authorization-at-dispatch.md)、[T85](85-redirect-privacy.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
