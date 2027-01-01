# 10: 浏览器与脚本登录、强制改密和退出

**Status:** done

**Blocked by:** [T08 独立内嵌管理台与同源访问](08-embedded-console.md)、[T09 首次初始化、中断续办与本机重置](09-initial-administrator.md)

**What to build:** 浏览器和独立脚本都能从首次登录完成强制改密、重新登录、查看自己及结束会话，执行同一组服务端访问限制。

## 验证结果

[复现步骤与判定](../evidence/10-user-sessions.md) · [专项记录](../evidence/10-user-sessions.txt) · [OpenAPI 3.1](../../../internal/proxyapi/openapi.yaml) · [主控说明](../../../pkg/cmd/proxy/server/README.md)

macOS arm64 已验证浏览器与独立脚本、到期边界、强制改密、两种退出、审计中断及重启清理。环境授权与通知由后续票继续，Linux amd64 浏览器整体验收由 T106 汇总。

## 验收判据

- [x] 浏览器先同源初始化，登录及状态改变请求校验同源和绑定的 CSRF 头。Cookie 具备 HttpOnly、SameSite，HTTPS 另加 Secure。
- [x] 脚本使用账号密码换取短期可撤销的不透明 Bearer 会话，GET /me 返回身份、总控权限、时限和到期时间。
- [x] 初始或临时密码仅可改密或退出，其他保护操作返回 403。改密使旧密码和全部会话失效，初始文件清理失败也不能复用。
- [x] 覆盖空闲 2 小时和签发满 24 小时先到者。只认真实交互或显式活动，后台查询不续期，支持退出当前或全部会话并留痕。
- [x] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [x] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [01.01 初始化中断](../spec.md#1-首次启动与实例接管)，由 [T33](33-remote-takeover.md) 负责整项验收。
- **协作取证** [02.01 登录与时限](../spec.md#2-用户与权限)，由 [T14](14-authorization-events.md) 负责整项验收。
- **协作取证** [02.02 角色与最后管理员](../spec.md#2-用户与权限)，由 [T13](13-environment-roles.md) 负责整项验收。
- **协作取证** [02.04 通知丢失与重连](../spec.md#2-用户与权限)，由 [T14](14-authorization-events.md) 负责整项验收。
- **协作取证** [12.02 浏览器](../spec.md#12-cli-与-web-兼容性)，由 [T106](106-browser-acceptance.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 对应用户故事

- [故事 3](../spec.md#管理与接入)　作为首位总控管理员，我希望安全取得一次性初始密码并强制改密，以便建立可追溯的管理身份。

## 开发顺序

- 功能开发，建议第 3 批。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T11](11-user-administration.md)、[T12](12-environment-workspace.md)

## 规格与决策来源

- 规格　[4.2 命令和启动](../spec.md#42-命令和启动) · [4.3 用户、会话与授权](../spec.md#43-用户会话与授权) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D07 用户权限](../../proxy-control-plane/issues/07-access.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
