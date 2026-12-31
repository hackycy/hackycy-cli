# 15: 开启 Agent 入口与签发接入文件

**Status:** ready-for-agent

**Blocked by:** [T13 环境成员及三种环境角色](13-environment-roles.md)

**What to build:** 环境管理员可在独立 Agent 入口签发、重签或作废指定环境的接入文件，通过可信渠道一次性交付给运维人员。

## 验收判据

- [ ] 仅在显式启用时建立专用 CA 与独立 mTLS 监听，入口证书、临时证书与正式身份信任独立于用户和业务 HTTPS，CA 私钥单独加密。
- [ ] 文件包含地址、CA 证书、环境 ID 和临时客户端证书及私钥。签发响应只交付一次，丢响应后只能核对状态或重签。
- [ ] 默认有效 30 分钟，每环境最多一份待使用。重签作废旧待用凭据，不影响已激活身份，作废和越权拒绝可追溯。
- [ ] 管理台和 /enrollments 列进度、原期限、可披露指纹和下一步，日志、审计和事件不含凭据原文。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。

## 规格验收与协作

- **协作取证** [04.01 登记、续期与吊销](../spec.md#4-agent-接入与通信)，由 [T102](102-agent-resilience.md) 负责整项验收。
- **协作取证** [07.11 期限与一次性交付](../spec.md#7-配置变更与并发)，由 [T97](97-replay-boundaries.md) 负责整项验收。
- **协作取证** [12.04 进程行为](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 6 批。可并行的同批票有 [T14](14-authorization-events.md)、[T21](21-local-observations.md)、[T25](25-offline-host-commit.md)、[T60](60-staged-certificate-material.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T16](16-agent-enrollment.md)、[T90](90-consistent-backup.md)

## 规格与决策来源

- 规格　[4.2 命令和启动](../spec.md#42-命令和启动) · [4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.7 用户 API](../spec.md#47-用户-api) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D03 远端接入调研](../../proxy-control-plane/issues/03-edge-evidence.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [远端接入调研](../../proxy-control-plane/research/edge-transport.md)仅作参考，轮询与隧道分别强制 mTLS。
