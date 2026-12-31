# 68: 远端材料交付与证书文件异常修复

**Status:** ready-for-agent

**Blocked by:** [T33 远端接管、完整验证与结果补报](33-remote-takeover.md)、[T63 共享已有证书换版与失败恢复](63-certificate-replacement.md)、[T64 后端信任 CA 与新旧信任过渡](64-backend-trust-ca.md)

**What to build:** 远端 Agent 只在获权任务内取得该次所需证书与信任材料，重连能识别文件异常并支持单独修复。

## 验收判据

- [ ] 经同一 mTLS 入口逐次核权，校验材料版本、归属、权限及内容。原生 JSON 仅含受管本机引用，下载后取消仍跟踪可能送达。
- [ ] 复跑已有证书共享换版和后端 CA 过渡，核对远端选择、失败保留旧套、无跨环境泄露，Caddy 只读本实例所需材料。
- [ ] 失联期间替换、删除或损坏在用已有证书文件，重连暂停全环境自动配置写入，保留允许的编辑、观测和独立续期，不单凭磁盘判漂移。
- [ ] 管理员可确认修复原材料或改为不再引用异常材料的完整配置，核实引用、文件和本机选证后只解除本项限制。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [06.06 换证与信任过渡](../spec.md#6-https-与信任管理)　共享已有证书换版分别测试覆盖不足、部署失败和成功，观察旧版可用材料保留及新握手实际选证。后端信任 CA 从旧到新旧并存再到仅新，核对只影响引用目标。失联期间改变已有证书文件，重连单独告警停推。查验 JSON 只含受管引用，上传私钥不进入用户响应、日志或审计。
  - 协作票　[T33](33-remote-takeover.md)、[T60](60-staged-certificate-material.md)、[T63](63-certificate-replacement.md)、[T64](64-backend-trust-ca.md)
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [10.01 先撤旧再启新](../spec.md#10-换机与旧机处置)，由 [T80](80-instance-replacement.md) 负责整项验收。
- **协作取证** [11.05 密钥和材料依赖](../spec.md#11-审计与灾难恢复)，由 [T92](92-material-retention.md) 负责整项验收。

## 对应用户故事

- [故事 24](../spec.md#配置提交与访问)　作为环境管理员，我希望一次核对全部引用后换证或过渡后端信任 CA，以便停用的 Host 也能再次安全启用。

## 开发顺序

- 功能开发，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T80](80-instance-replacement.md)、[T92](92-material-retention.md)、[T99](99-caddy-compatibility.md)、[T100](100-shared-ca-rollback.md)

## 规格与决策来源

- 规格　[4.5 Agent 登记与管理通道](../spec.md#45-agent-登记与管理通道) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.15 状态协调与下发](../spec.md#415-状态协调与下发) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D08 Agent 身份](../../proxy-control-plane/issues/08-agent-identity.md#answer) · [D09 轮询与诊断](../../proxy-control-plane/issues/09-transport.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D14 状态协调](../../proxy-control-plane/issues/14-loop.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
