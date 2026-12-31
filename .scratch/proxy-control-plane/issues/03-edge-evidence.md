# Portainer 如何隔离环境并按需建立出站管理通道

Type: research
Label: wayfinder:research
Status: resolved
Assignee: Leo Yang
Blocked by:

## Question

查明 Portainer 的环境选择、访问边界及 Edge Agent 在注册、轮询、按需反向隧道、闲置关闭和重连时各端的责任与连接方向。哪些端口属于服务端，哪些状态只能说明心跳？

查证身份材料和 mTLS 的适用范围，区分该产品机制、版本或版本授权限制与本项目必须双向认证的要求。只调查单端点管理，不引入多主机发布模型。

调研结果供[环境如何接入、识别、换机和解除管理](05-environment.md)、[Agent 如何通过 mTLS 绑定到唯一环境](08-agent-identity.md)讨论。

## Answer

Portainer 按用户和团队过滤环境，进入后仍受资源权限限制。标准 Edge Agent 出站轮询 Server 的 9443，按需向 Server 的 8000 建反向隧道。闲置可关隧道，轮询继续。心跳只说明近期报到，无法证明通道就绪或配置已生效。

Portainer 的 mTLS 是商业版可选能力。Agent 2.39.0 的隧道使用服务端指纹和会话凭据，仅在 FIPS 模式下显式传入 TLS 证书。本项目要求双向认证，证书如何绑定唯一环境仍待讨论。

[调查全文](../research/edge-transport.md) · 本地分支 `research/proxy-edge-transport` · 提交 `267e3cc`
