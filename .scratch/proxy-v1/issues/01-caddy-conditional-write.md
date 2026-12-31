# 01: Caddy 根配置条件写入验证

**Status:** done

**Blocked by:** None (can start immediately)

**What to build:** 交付可重复运行的独立实例实验，让维护者判断某个 Caddy 构建能否安全替换整份运行配置。首个候选为 v2.11.9 官方标准构建。

## 验证结果

[独立实例复现步骤与判定](../evidence/01-caddy-conditional-write.md) · [完整实测记录](../evidence/01-caddy-conditional-write.txt) · [验收测试](../../../acceptance/caddy_conditional_write_test.go)

官方 v2.11.9 macOS arm64 标准构建通过本票验证。构建准入及组合支持仍待 T20、T99 汇总。

## 验收判据

- [x] 记录实际构建标识、模块组合、本机管理端点、起始配置和外部客户端看到的旧服务，禁止在用户实例试写。
- [x] 两个调用方读取同一份 GET /config/ 根 ETag，先后用原值作为 If-Match 向 POST /config/ 提交不同的完整原生 JSON。第一份读回一致，第二份收到 412 且不覆盖前者。
- [x] 另用新条件提交会被拒绝的配置，重新检查管理端可达、整份读回和旧服务实际转发，单列失联或证据不足。
- [x] 记录条件缺失、响应中断和外部改后改回的判断边界，不使用 /load、子树条件或摘要替代根条件。
- [x] 交付可复现步骤、环境和版本、期望与实际结果、失败或未验证的范围及证据。验证票可记录不支持的结论，相关能力仍须取得通过证据才能开放。

## 规格验收与协作

- **协作取证** [01.02 构建准入](../spec.md#1-首次启动与实例接管)，由 [T20](20-instance-preflight.md) 负责整项验收。
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 技术验证，建议第 1 批。可并行的同批票有 [T02](02-caddy-recovery-restart.md)、[T03](03-caddy-certificate-selection.md)、[T04](04-management-endpoint-isolation.md)、[T05](05-forwarding-error-evidence.md)、[T06](06-storage-durability.md)、[T07](07-proxy-server-command.md)。可立即开始。
- 直接后续票　[T20](20-instance-preflight.md)、[T24](24-not-found-preview.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D02 Caddy 证据](../../proxy-control-plane/issues/02-caddy-evidence.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
- [Caddy 管理接口调研](../../proxy-control-plane/research/caddy-admin.md)。调研仅说明证据范围，兼容性由独立实例实测判定。
