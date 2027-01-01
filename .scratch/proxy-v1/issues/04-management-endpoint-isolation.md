# 04: 业务转发与管理端点隔离验证

**Status:** done

**Blocked by:** None (can start immediately)

**What to build:** 确认反向代理和健康检查在允许本机及内网业务地址的同时可以隔离管理端点，为不满足前提的部署给出拒绝依据。

## 验证结果

[独立实例复现步骤与准入条件](../evidence/04-management-endpoint-isolation.md) · [脱敏实测记录](../evidence/04-management-endpoint-isolation.txt) · [验收测试](../../../acceptance/caddy_management_endpoint_isolation_test.go)

官方 v2.11.9 macOS arm64 的原生转发配置未隔离三个管理替身。对测试进程限制三个管理端口的 TCP 出站后，直接地址和域名两组均为零连接，回环和同机内网业务均可达。仅通过本次单机组合，无法证明部署隔离时拒绝相关能力。

## 验收判据

- [x] 独立布置有调用计数的业务端与代表 Caddy 管理、主控管理、Agent 管理的受控测试端点。
- [x] 分别测试直接地址和解析到受保护端点的域名，普通请求、WebSocket 及主动健康检查都不能把业务送至管理端。
- [x] 用正常回环、内网 IP 和域名业务目标作对照，证明合法流量仍能到达。
- [x] 逐构建列出原生可保证的部分、必须由部署隔离的部分及可核实条件。条件不能证明时拒绝相关能力。
- [x] 交付可复现步骤、环境和版本、期望与实际结果、失败或未验证的范围及证据。验证票可记录不支持的结论，相关能力仍须取得通过证据才能开放。

## 规格验收与协作

- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [05.18 受限扩展与隔离](../spec.md#5-host-与请求转发)，由 [T59](59-build-migration.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 技术验证，建议第 1 批。可并行的同批票有 [T01](01-caddy-conditional-write.md)、[T02](02-caddy-recovery-restart.md)、[T03](03-caddy-certificate-selection.md)、[T05](05-forwarding-error-evidence.md)、[T06](06-storage-durability.md)、[T07](07-proxy-server-command.md)。可立即开始。
- 直接后续票　[T45](45-http-websocket.md)

## 规格与决策来源

- 规格　[4.2 命令和启动](../spec.md#42-命令和启动) · [4.10 反向代理](../spec.md#410-反向代理) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
- [转发与自动 HTTPS 调研](../../proxy-control-plane/research/site-tls.md)。调研仅说明证据范围，兼容性由独立实例实测判定。
