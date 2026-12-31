# 24: 未绑定环境预览首个 404 Host

**Status:** ready-for-agent

**Blocked by:** [T01 Caddy 根配置条件写入验证](01-caddy-conditional-write.md)、[T02 整版恢复与受管文件重启验证](02-caddy-recovery-restart.md)、[T12 创建环境与总控工作区导航](12-environment-workspace.md)

**What to build:** 用户在未绑定环境的 Hosts 单页输入精确域名，选择仅 HTTP 的返回 404 类型，可从预览核对将在哪个环境生效。

## 验收判据

- [ ] 新环境使用已验证的标准目标构建。已核实在线、暂时离线和未验证能力分别处理，不把候选版本直接当作支持。
- [ ] 只接受适用通用字段，检查精确域名原输入、规范值及占用，按原下标列出可披露问题。无须创建后端或额外代理对象。
- [ ] 管理台使用 A 表单，预览显示环境名、域名、入口、前后去向和风险，返回修改保留输入。脚本可调用 POST /hosts/preview。
- [ ] 用同一不可变快照重复编译完整原生目标，结果可比较，字段可追溯。预览不建版、不写实例、不发业务请求。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [05.01 规范化与查重](../spec.md#5-host-与请求转发)，由 [T44](44-domain-reservations.md) 负责整项验收。
- **协作取证** [05.02 输入边界](../spec.md#5-host-与请求转发)，由 [T69](69-redirect-input.md) 负责整项验收。
- **协作取证** [05.07 单页与三种类型](../spec.md#5-host-与请求转发)，由 [T74](74-redirect-branches.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 5 批。可并行的同批票有 [T13](13-environment-roles.md)、[T20](20-instance-preflight.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T25](25-offline-host-commit.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [管理台交互原型](../../proxy-control-plane/prototype/console.html)仅参考 A 单页表单，演示数据不作产品验收依据。
