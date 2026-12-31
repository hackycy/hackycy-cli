# 27: 首次授权接管与根条件应用

**Status:** ready-for-agent

**Blocked by:** [T21 本机周期观测与现场状态查询](21-local-observations.md)、[T25 保存首个 Host 与原请求查询](25-offline-host-commit.md)

**What to build:** 管理员为通过检查的实例单独授权接管，通过本地执行方应用首份完整期望并以读回建立配置基线。

## 验收判据

- [ ] 环境与实例双向唯一，实例目录排他写入。仅身份、权限、启动来源、条件能力均可信且最新读回为空或完整模板才可写。
- [ ] 登记、检查与接管分别记录。重新核对授权人、环境、绑定、目标、现场及审计，持久记录操作、尝试和本机写入意图，交接时记下发。
- [ ] 最新 GET /config/ 根 ETag 原样用作 If-Match，一次 POST /config/ 提交整份原生 JSON。412 停止重读，禁止无条件写入和 /load。
- [ ] 写后读回核实加载才建基线，启动与最后可用仍待验证。自定义内容、缺基线和来源不明均保留现场。主控重启不能自行重绑。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [01.03 接管资格](../spec.md#1-首次启动与实例接管)　分别准备空实例、完整初始化模板、自定义配置、曾受管却缺基线及启动来源不明的实例。仅前两种在身份、来源、权限和授权均核实后可写。其余保留现场并说明拒绝或暂停原因。重启主控不能自行重绑。同目录重复启动明确失败，原执行方继续工作。
  - 协作票　[T06](06-storage-durability.md)、[T20](20-instance-preflight.md)、[T21](21-local-observations.md)、[T25](25-offline-host-commit.md)
- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。

## 对应用户故事

- [故事 7](../spec.md#管理与接入)　作为环境管理员，我希望先检查实例和启动来源再决定接管，以免覆盖现有业务或丢失外部设置。

## 开发顺序

- 功能开发，建议第 7 批。可并行的同批票有 [T16](16-agent-enrollment.md)、[T26](26-host-lifecycle.md)、[T76](76-host-history.md)、[T90](90-consistent-backup.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T28](28-unresolved-local-write.md)、[T29](29-runtime-verification.md)

## 规格与决策来源

- 规格　[4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.7 用户 API](../spec.md#47-用户-api) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D02 Caddy 证据](../../proxy-control-plane/issues/02-caddy-evidence.md#answer) · [D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
