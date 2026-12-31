# 82: 旧机材料清单与证书密钥处置

**Status:** ready-for-agent

**Blocked by:** [T80 候选机检查与普通、强制换机](80-instance-replacement.md)

**What to build:** 管理员可按原绑定核实旧机可能持有的材料，逐项记录换钥、吊销和清除范围。

## 验收判据

- [ ] 分列最后运行版、可能加载版和两套恢复材料。V11 许可回执丢失列可能加载，V12 仅下载取消也应列潜在残留。
- [ ] 按版本、域名和副本核查已有与自动私钥、ACME 账户、Agent 身份、信任 CA、临时文件、磁盘、备份及快照，不把局部销毁外推。
- [ ] 疑似泄露须换钥并向签发机构申请吊销，先复核仍依赖的 Host。不同公钥且新机实际选用才能认定换钥。
- [ ] 分别记录申请、机构确认、待处理、失败或未知。换钥、过期、吊销不能替代旧机及副本清除证据，主控不向旧机发送清理指令。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [10.02 流量、停服和材料](../spec.md#10-换机与旧机处置)，由 [T83](83-decommissioning-closure.md) 负责整项验收。
- **协作取证** [10.03 结案与重开](../spec.md#10-换机与旧机处置)，由 [T83](83-decommissioning-closure.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 17 批。可并行的同批票有 [T81](81-traffic-cutover.md)、[T85](85-redirect-privacy.md)、[T88](88-emergency-access-restriction.md)、[T99](99-caddy-compatibility.md)、[T100](100-shared-ca-rollback.md)、[T103](103-recovery-failures.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T83](83-decommissioning-closure.md)

## 规格与决策来源

- 规格　[4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.18 换机与旧机处置](../spec.md#418-换机与旧机处置) · [4.19 审计与紧急阻断](../spec.md#419-审计与紧急阻断) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D15 审计](../../proxy-control-plane/issues/15-audit.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D20 旧机处置](../../proxy-control-plane/issues/20-old-host.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
