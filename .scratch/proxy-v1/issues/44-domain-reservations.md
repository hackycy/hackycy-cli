# 44: 国际化域名、通配符与真实入口归属

**Status:** ready-for-agent

**Blocked by:** [T03 精确域名、通配符与 SNI 选证验证](03-caddy-certificate-selection.md)、[T26 Host 完整替换、启停和删除](26-host-lifecycle.md)、[T30 原子提交实例恢复材料](30-recovery-materials.md)

**What to build:** 同一环境按规范域名独占声明，并按实际入口准确选择精确 Host 或单层通配符，用户可以核对原输入和真实命中。

## 验收判据

- [ ] 严格校验来源原文，依 UTS #46 非过渡模式统一点、一个末尾根点和小写 ASCII，检查 Punycode、双向、连接符与合法通配前缀。
- [ ] 验证每段 1–63 字节、总长含通配前缀至 253。拒绝单标签来源、IP、歧义 IPv4、非法通配及自带端口，Unicode 与 ASCII 并列显示。
- [ ] 同 Host、同环境及停用对象的重复全部按原下标报 422，合法集合按规范名升序回读，审计与差异同值，乙同名合法。
- [ ] 按实际 HTTP 80、HTTPS 443 和声明端口核对，精确优先，通配只覆盖一层。停用或协议不可用无回落，删除才重新判断。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.01 规范化与查重](../spec.md#5-host-与请求转发)　在甲用 `App.Example.com.`、`bücher.example` 创建仅 HTTP 的 Host。表单可核对原输入和国际化名称，API 按顺序回读 `app.example.com`、`xn--bcher-kva.example`，差异与审计使用同一规范名。乙保存相同名称成功。甲内跨 Host 重复（含停用项）、单个 Host 的 `domains[0]` 和 `domains[2]` 等价、重复通配符均返回 `422`，指出原始字段与甲的冲突对象，无乙的信息。
  - 协作票　[T24](24-not-found-preview.md)、[T25](25-offline-host-commit.md)、[T26](26-host-lifecycle.md)
- **协作取证** [05.03 服务端口](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.05 通配符接手](../spec.md#5-host-与请求转发)，由 [T72](72-wildcard-handoff.md) 负责整项验收。
- **协作取证** [05.08 路径优先级](../spec.md#5-host-与请求转发)，由 [T46](46-custom-paths.md) 负责整项验收。
- **协作取证** [06.01 离线筛选与覆盖](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [07.04 等价重送](../spec.md#7-配置变更与并发)，由 [T71](71-redirect-responses.md) 负责整项验收。

## 对应用户故事

- [故事 18](../spec.md#配置提交与访问)　作为配置编辑者，我希望核对国际化域名、通配符、精确声明及端口归属，以免停用或删除后流量去错地方。

## 开发顺序

- 功能开发，建议第 10 批。可并行的同批票有 [T19](19-agent-ca-migration.md)、[T23](23-on-demand-diagnostics.md)、[T31](31-independent-startup.md)、[T32](32-execution-permit.md)、[T38](38-automatic-rollback.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T45](45-http-websocket.md)、[T61](61-existing-certificate.md)

## 规格与决策来源

- 规格　[4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
