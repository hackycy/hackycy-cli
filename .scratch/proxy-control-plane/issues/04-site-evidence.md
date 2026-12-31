# 常用站点操作和自动 HTTPS 有哪些能力与限制

Type: research
Label: wayfinder:research
Status: resolved
Assignee: Leo Yang
Blocked by:

## Question

从 Nginx Proxy Manager 的一手资料核对简化建站、常用开关、证书与高级配置入口，再查 Caddy 原生 JSON 与自动 HTTPS 对应能力和限制。聚焦域名、路径、多个上游、WebSocket、TLS 和已有证书。

明确默认模块、额外模块、ACME 挑战、通配符、持久化、私钥位置及离线续期的条件。说明为何加载回执不能替代证书或站点可用性证据。只列事实和差异，不替用户确定表单或证书归属。

调研结果供[一个环境中的 Host 如何决定访问去向](10-route.md)、[每个环境的 HTTPS 证书由谁签发、保管和续期](11-certificate.md)、[怎样让操作者选对环境并看懂建站结果](18-console.md)讨论。

## Answer

[Nginx Proxy Manager 的路径表单](https://github.com/NginxProxyManager/nginx-proxy-manager/blob/v2.17.1/frontend/src/components/Form/LocationsFields.tsx#L44-L51)每条指定一个目标，Caddy [同一条代理规则可列多个上游](https://github.com/caddyserver/caddy/blob/v2.11.9/modules/caddyhttp/reverseproxy/reverseproxy.go#L104-L134)。Caddy [自动签发与续期在后台执行](https://caddyserver.com/docs/automatic-https#errors)，控制面离线时能否续期取决于实际签发方、存储和验证通路。[手工加载的材料需另行更新](https://github.com/caddyserver/caddy/blob/v2.11.9/modules/caddytls/tls.go#L59-L72)。[加载回执](https://caddyserver.com/docs/api#post-load)只能说明配置处理结果，证书和业务访问还需分别验证。

[调查全文](../research/site-tls.md) 见研究分支 `research/proxy-site-tls` 的提交 `ade1acf92f7376bc0db45c58e542e37744431f05`。
