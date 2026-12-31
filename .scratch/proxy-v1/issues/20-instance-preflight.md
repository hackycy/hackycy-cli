# 20: 本机实例只读检查与构建准入

**Status:** ready-for-agent

**Blocked by:** [T01 Caddy 根配置条件写入验证](01-caddy-conditional-write.md)、[T02 整版恢复与受管文件重启验证](02-caddy-recovery-restart.md)、[T12 创建环境与总控工作区导航](12-environment-workspace.md)

**What to build:** 环境管理员能只读检查本机 Caddy 并了解可否接管，维护者可按实测结果登记构建能力。

## 验收判据

- [ ] 核对 ycy 持久实例 ID、端点对应进程、启动参数、服务定义、数据目录、实际文件、磁盘权限、管理路径与历史。instance.uuid 只能辅助。
- [ ] 检查固定原生 JSON 启动来源，拒绝 Caddyfile、--watch、--resume、动态加载器及第二来源。真实构建及根 ETag 只读核对。
- [ ] 区分空配置、完整初始化模板、自定义内容、曾受管缺基线和无法核实。未知内容仅给脱敏原因，不读取外部密钥、不覆盖现场。
- [ ] 汇入条件竞争、加载失败保护、真实转发和重启实验。区分能力未验证与临时不可达，未验证构建仅供诊断，不在用户实例试写。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [01.02 构建准入](../spec.md#1-首次启动与实例接管)　Caddy v2.11.9 官方标准构建仍是候选。在独立实例读回根配置，带最新根 ETag 向 `POST /config/` 写入整份 JSON，验证成功读回、过期条件返回 `412`、加载失败保留旧配置与转发、按受管文件重启。逐构建留证，通过后才列入兼容清单。未验证构建只读诊断。
  - 协作票　[T01](01-caddy-conditional-write.md)、[T02](02-caddy-recovery-restart.md)
- **协作取证** [01.03 接管资格](../spec.md#1-首次启动与实例接管)，由 [T27](27-authorized-takeover.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 5 批。可并行的同批票有 [T13](13-environment-roles.md)、[T24](24-not-found-preview.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T21](21-local-observations.md)

## 规格与决策来源

- 规格　[4.2 命令和启动](../spec.md#42-命令和启动) · [4.4 环境与实例绑定](../spec.md#44-环境与实例绑定) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D01 接管与漂移](../../proxy-control-plane/issues/01-ownership.md#answer) · [D02 Caddy 证据](../../proxy-control-plane/issues/02-caddy-evidence.md#answer) · [D05 环境生命周期](../../proxy-control-plane/issues/05-environment.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [Caddy 管理接口调研](../../proxy-control-plane/research/caddy-admin.md)。调研仅说明证据范围，兼容性由独立实例实测判定。
