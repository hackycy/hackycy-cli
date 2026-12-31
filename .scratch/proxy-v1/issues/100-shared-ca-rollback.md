# 100: 共享 CA 故障与跨环境整版恢复判例

**Status:** ready-for-agent

**Blocked by:** [T31 无管理进程的独立启动检查](31-independent-startup.md)、[T52 代理转发错误与观察期故障归因](52-forwarding-attribution.md)、[T67 四种 HTTPS 运行与回滚结果](67-https-rollback.md)、[T68 远端材料交付与证书文件异常修复](68-remote-certificate-repair.md)、[T76 从 Host 追溯版本、操作与历史证据](76-host-history.md)

**What to build:** 在 Linux amd64 独立多主机上，用浏览器和脚本各复现一次 §5.2 完整判例，证明甲的单路径故障能触发整版恢复，乙仍可独立变更。

## 验收判据

- [ ] 准备甲两条路径复用双 HTTPS 节点，V10 信任两条链，V11 只信任 CA 2。保持后端、名称、链和节点顺序不变，禁用主被动检查。
- [ ] 用改写后的 URI 哈希稳定指向不同节点，切换前 5 分钟内留成功对照。切换后 60 秒内用新连接先证实节点二成功，再连续两次验证节点一的同类 TLS 故障。
- [ ] 核对字段归因、原操作失败和关联整版恢复，期望 V11、运行 V10。复验前标转发待核实，独立客户端复验两路径。另在观察期保存 V12 并保留。
- [ ] 持续访问乙并完成乙变更，停管理进程后实际重启甲再验 V10。核对审计链及初始化拒绝、首次无可回滚版本和归因条件不足的对照。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [08.01 首次失败](../spec.md#8-原子生效与回滚)　分别让首次加载被拒、首次切换后失败。前者核实初始化配置仍在，无需回滚。后者没有最后可用版本，保留现场并停写。已有 V10 时执行 5.2 的完整判例。
  - 协作票　[T02](02-caddy-recovery-restart.md)、[T27](27-authorized-takeover.md)、[T28](28-unresolved-local-write.md)、[T29](29-runtime-verification.md)、[T30](30-recovery-materials.md)、[T31](31-independent-startup.md)、[T38](38-automatic-rollback.md)、[T52](52-forwarding-attribution.md)、[T64](64-backend-trust-ca.md)
- [ ] **最终验收** [08.02 错误归因](../spec.md#8-原子生效与回滚)　对照后端实际返回的同码业务响应和代理无节点 `503`、连接或 TLS 失败 `502`、等待超时 `504`。改变 5 分钟内的成功对照、60 秒内连续同类错误次数及可归因性。单次错误、无对照、无法归因、原 WebSocket 断开均不足以据此回滚。新握手复核确认本次切换选证错误，可立即判失败。无业务流量时路径保留未验证。
  - 协作票　[T05](05-forwarding-error-evidence.md)、[T38](38-automatic-rollback.md)、[T49](49-backend-tls.md)、[T50](50-node-selection.md)、[T51](51-backend-health.md)、[T52](52-forwarding-attribution.md)、[T67](67-https-rollback.md)
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 对应用户故事

- [故事 32](../spec.md#故障恢复与追溯)　作为环境管理员，我希望可归因的变更故障触发整版自动回滚，以便恢复原有服务并保留新期望供修正。

## 开发顺序

- 集成验收，建议第 17 批。可并行的同批票有 [T81](81-traffic-cutover.md)、[T82](82-former-instance-materials.md)、[T85](85-redirect-privacy.md)、[T88](88-emergency-access-restriction.md)、[T99](99-caddy-compatibility.md)、[T103](103-recovery-failures.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.10 反向代理](../spec.md#410-反向代理) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.17 实例恢复材料与独立重启](../spec.md#417-实例恢复材料与独立重启) · [5.2 完整判例](../spec.md#52-完整判例) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
