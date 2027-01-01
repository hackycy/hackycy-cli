# 12: 创建环境与总控工作区导航

**Status:** done

**Blocked by:** [T10 浏览器与脚本登录、强制改密和退出](10-user-sessions.md)

**What to build:** 登录后可创建、选择和重命名环境，从总控进入对应 Hosts 工作区。每个标签页保持自己的环境，主控不自动创建本地环境。

## 验证结果

[复现与判定](../evidence/12-environment-workspace.md) · [专项记录](../evidence/12-environment-workspace.txt) · [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml) · [主控说明](../../../pkg/cmd/proxy/server/README.md)

在 macOS arm64 上核对双入口、两个标签页、权限变化、迟到查询、重启和审计中断。实例接管、成员管理、Host 编辑和审计查询由对应票接续。

## 验收判据

- [x] 总控按权限展示环境、用户与全局审计入口。首次引导区分本机接入和添加远端，允许长期未绑定，普通重启不擅自启用或重绑。
- [x] 名称跨本地和远端忽略大小写及首尾空格查重，描述可维护，重命名不改变稳定 ID。总控自动拥有新环境管理权。
- [x] 进入环境切换整套菜单，页头常显环境名和位置，提供返回总控。URL 使用环境 ID，刷新和深链先核权，无权及不存在均不串到同名对象。
- [x] 两个标签页选择不同环境，离开有输入的页面时列明原环境和目的地，可留在原页或放弃退出，迟到数据不得跨页回填。
- [x] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [x] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [02.02 角色与最后管理员](../spec.md#2-用户与权限)，由 [T13](13-environment-roles.md) 负责整项验收。
- **协作取证** [02.04 通知丢失与重连](../spec.md#2-用户与权限)，由 [T14](14-authorization-events.md) 负责整项验收。
- **协作取证** [05.04 隔离查环](../spec.md#5-host-与请求转发)，由 [T70](70-redirect-cycle-preview.md) 负责整项验收。
- **协作取证** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。
- **协作取证** [12.02 浏览器](../spec.md#12-cli-与-web-兼容性)，由 [T106](106-browser-acceptance.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 4 批。可并行的同批票有 [T11](11-user-administration.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T13](13-environment-roles.md)、[T20](20-instance-preflight.md)、[T24](24-not-found-preview.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [管理台交互原型](../../proxy-control-plane/prototype/console.html)仅参考 A 单页表单，演示数据不作产品验收依据。
