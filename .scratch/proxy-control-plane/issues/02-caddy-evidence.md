# Caddy 对配置读回、原子更新和故障恢复有哪些保证

Type: research
Label: wayfinder:research
Status: resolved
Assignee: Leo Yang
Blocked by:

## Question

从 Caddy 官方 API 文档和带版本的源码核实原生 JSON 加载、条件写入与并发修改、配置读回和适配器的边界。已有手工配置是否能无损还原？哪些现象能证明发生漂移？

区分加载拒绝、回执丢失、加载后上游或 TLS 失败、管理端变化、磁盘保存失败与进程重启。哪些保证由 Caddy 提供，哪些仍需控制面或 Agent 验证？核对已有本地 Caddy 调研的适用范围，注明版本和未实测情形。

调研结果供[接管 Caddy 后，谁能改配置，发现漂移怎么办](01-ownership.md)、[主控、Agent 和 Caddy 各自如何启动与独立存活](06-runtime.md)、[单环境的原子生效和自动回滚以什么为准](13-atomic.md)讨论。

## Answer

Caddy v2.11.9 的 `GET /config/` 返回原始 JSON 配置树，无法无损还原 Caddyfile 或外部密钥。按环境比较新读回与已确认基线，排除在途写入和过期观测。磁盘改动、证书续期或新期望尚未下发，均不足以证明运行配置漂移。

Caddy 将条件写入标记为实验性能力。整份 JSON 可用根 ETag 配合 `If-Match` 写入 `POST /config/`，摘要不符返回 412。`/load` 不检查此条件。同步拒绝会保留旧应用，管理端可能已换址。丢失回执应重读。上游与 TLS 可用性、保存和重启恢复均需另验，恢复旧版也需再次加载并验证。

[调查全文](../research/caddy-admin.md) 记录官方文档、带版本源码及待实测场景。本次未运行故障实验。研究分支 `research/proxy-caddy-admin`，提交 `fa6cd70`。
