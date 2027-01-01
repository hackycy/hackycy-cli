# 13: 环境成员及三种环境角色

**Status:** done

**Blocked by:** [T11 用户管理与最后管理员保护](11-user-administration.md)、[T12 创建环境与总控工作区导航](12-environment-workspace.md)

**What to build:** 环境管理员可按准确用户名授予、变更或撤销本环境角色，同一用户在不同环境的可见内容和操作相互独立。

## 验证结果

[复现与判定](../evidence/13-environment-roles.md) · [专项记录](../evidence/13-environment-roles.txt) · [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml) · [主控说明](../../../pkg/cmd/proxy/server/README.md)

在 macOS arm64 上核对双入口的角色矩阵、成员变更即时生效、总控降级与同名重建、最后总控管理员并发保护、审计与重送中断及脚本查询。

## 验收判据

- [x] 创建环境可同时指定已有用户为管理员，创建本身不另授显式角色。每人每环境最多一个显式角色，只列本环境成员。
- [x] 构造甲管理员、乙只读、丙不可见的同一用户。检查列表、深链、关联查询和写操作，分别返回 401、403 或 404，授权先于问题披露。
- [x] 环境成员变更立即生效，不退出其他环境，不得修改总控身份。撤掉最后显式管理员有提示，总控仍有管理权。
- [x] 总控降级撤销全部会话，重新登录仅保留显式角色。对照总控并发保护及同名新用户，核实角色矩阵在服务端执行。
- [x] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [x] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- [x] **最终验收** [02.02 角色与最后管理员](../spec.md#2-用户与权限)　同一用户管理甲、只读乙、不可见丙。双入口核对列表、深链及写入，未登录、无权写可见环境、不可见目标分别为 `401/403/404`。总控降级撤销会话，重新登录仅保留显式授权。并发禁用、删除或降级最后可用的总控管理员，提交后仍须至少一位可用。
  - 协作票　[T10](10-user-sessions.md)、[T11](11-user-administration.md)、[T12](12-environment-workspace.md)
- **协作取证** [02.04 通知丢失与重连](../spec.md#2-用户与权限)，由 [T14](14-authorization-events.md) 负责整项验收。
- **协作取证** [07.03 拒绝与定位](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [11.03 四种身份](../spec.md#11-审计与灾难恢复)，由 [T86](86-audit-visibility.md) 负责整项验收。

## 对应用户故事

- [故事 5](../spec.md#管理与接入)　作为环境管理员，我希望按准确用户名授予本环境角色，以便让同一用户管理甲、只读乙且看不到丙。

## 开发顺序

- 功能开发，建议第 5 批。可并行的同批票有 [T20](20-instance-preflight.md)、[T24](24-not-found-preview.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T14](14-authorization-events.md)、[T15](15-enrollment-credentials.md)、[T60](60-staged-certificate-material.md)、[T76](76-host-history.md)

## 规格与决策来源

- 规格　[4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
