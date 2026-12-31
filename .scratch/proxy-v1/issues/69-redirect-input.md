# 69: 固定跳转网址与临时样例输入检查

**Status:** ready-for-agent

**Blocked by:** [T26 Host 完整替换、启停和删除](26-host-lifecycle.md)

**What to build:** 编辑者能先校验可公开的固定跳转网址与当前页临时样例，核对规范入口并安全修正不合规输入。

## 验收判据

- [ ] 来源只收合法多标签域名或单层通配。目标只收完整 HTTP(S) 网址，允许单标签、标准四段十进制 IPv4 和无区域标识的方括号 IPv6，拒绝账号、动态占位符和歧义地址。
- [ ] 校验主机转义与 ASCII 端口 1–65535，去前导零和默认端口，其他端口保留。固定空路径补根，保留模式目标只可为空路径或根且无查询片段。
- [ ] 逐段检查路径、所有查询项、片段及样例普通头的凭据名、赋值和可识别格式，覆盖转义和分隔符变体。拒绝敏感头、正文和真实请求导入，不改写合法输入。
- [ ] 先核权。命中仅返回 422、部分、原项序号、字段、原因与建议，不回显问题值，不生成含问题值预览或持久化样例。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.02 输入边界](../spec.md#5-host-与请求转发)　分别测 ASCII 转换后每段 63、64 字节和整名 253、254 字节，含通配符前缀和单个末尾根点的计数。拒绝空白、空段、下划线、无效 Punycode、非法通配符、来源带协议或端口。用 `nas`、标准 IPv4 和方括号 IPv6 验证来源拒绝、目标允许。目标用 `127.1`、`010.0.0.1`、`app.123`、区域标识、主机名百分号转义或通配符均拒绝。显式端口测空值、0、1、65535、65536，只有 1 和 65535 通过。
  - 协作票　[T24](24-not-found-preview.md)、[T26](26-host-lifecycle.md)
- **协作取证** [05.03 服务端口](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.04 隔离查环](../spec.md#5-host-与请求转发)，由 [T70](70-redirect-cycle-preview.md) 负责整项验收。
- **协作取证** [05.12 逐跳响应](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.13 两种网址模式](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.14 循环与确认](../spec.md#5-host-与请求转发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [05.17 客户端片段](../spec.md#5-host-与请求转发)，由 [T75](75-redirect-fragments.md) 负责整项验收。
- **协作取证** [07.01 完整网址与摘要](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.03 拒绝与定位](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.04 等价重送](../spec.md#7-配置变更与并发)，由 [T71](71-redirect-responses.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 8 批。可并行的同批票有 [T17](17-agent-activation.md)、[T28](28-unresolved-local-write.md)、[T29](29-runtime-verification.md)、[T53](53-host-batch.md)、[T91](91-key-rotation.md)、[T93](93-restore-generation.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T70](70-redirect-cycle-preview.md)

## 规格与决策来源

- 规格　[4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
