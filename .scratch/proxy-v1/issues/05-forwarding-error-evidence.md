# 05: Caddy 转发错误与单路径归因验证

**Status:** done

**Blocked by:** None (can start immediately)

**What to build:** 证明实际转发失败可被定位到一个转发位置，并明确证据不足时的呈现，供后续整版回滚判断使用。

## 验证结果

[独立实例复现步骤与归因边界](../evidence/05-forwarding-error-evidence.md) · [脱敏实测记录](../evidence/05-forwarding-error-evidence.txt) · [验收测试](../../../acceptance/caddy_forwarding_error_evidence_test.go)

官方 v2.11.9 macOS arm64 单机串行验证通过。共享目标移除 CA 1 后，节点二对应路径保持 200，节点一对应路径连续两次 TLS 失败，定位到后端信任 CA 版本。后端同码响应与旧 WebSocket 关闭单列，来源或成功对照缺失时保留未知。并发归因与整版回滚仍须另验。

## 验收判据

- [x] 用两条路径和可辨识节点建立成功对照，记录 Host、位置、目标、节点、请求类别、阶段与时间，不保留访客原文。
- [x] 分别复现无节点 503、连接或 TLS 失败 502、响应超时 504，以及后端实际返回同码和内容，标明能区分来源的证据。
- [x] 分别观测旧 WebSocket 因重载断开、新连接升级失败、另一条路径成功，验证不会混为同一位置的连续故障。
- [x] 按 §5.2 选取单路径信任变更，标明是否能定位到改动字段。缺少来源或对照时明确记未知，不以状态码代替归因。
- [x] 交付可复现步骤、环境和版本、期望与实际结果、失败或未验证的范围及证据。验证票可记录不支持的结论，相关能力仍须取得通过证据才能开放。

## 规格验收与协作

- **协作取证** [05.09 改写、分配与健康](../spec.md#5-host-与请求转发)，由 [T52](52-forwarding-attribution.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [08.02 错误归因](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 技术验证，建议第 1 批。可并行的同批票有 [T01](01-caddy-conditional-write.md)、[T02](02-caddy-recovery-restart.md)、[T03](03-caddy-certificate-selection.md)、[T04](04-management-endpoint-isolation.md)、[T06](06-storage-durability.md)、[T07](07-proxy-server-command.md)。可立即开始。
- 直接后续票　[T51](51-backend-health.md)

## 规格与决策来源

- 规格　[4.10 反向代理](../spec.md#410-反向代理) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.2 完整判例](../spec.md#52-完整判例) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
- [转发与自动 HTTPS 调研](../../proxy-control-plane/research/site-tls.md)。调研仅说明证据范围，兼容性由独立实例实测判定。
