# 111: 首版完整证据审查与发布判定

**Status:** ready-for-agent

**Blocked by:** [T97 事务、期限与跨恢复代次重放验收](97-replay-boundaries.md)、[T98 三个关键批量场景双入口验收](98-batch-parity.md)、[T99 Caddy 全部必测组合兼容性验收](99-caddy-compatibility.md)、[T100 共享 CA 故障与跨环境整版恢复判例](100-shared-ca-rollback.md)、[T101 真实公网签发与入口信任验收](101-public-acme.md)、[T102 多主机 Agent 身份、通道与断线验收](102-agent-resilience.md)、[T103 恢复异常、人工动作与撤权组合验收](103-recovery-failures.md)、[T104 多环境生命周期与落后备份灾难演练](104-disaster-drill.md)、[T105 CLI、架构及既有工程回归](105-engineering-regression.md)、[T106 Linux amd64 真实浏览器验收](106-browser-acceptance.md)、[T108 Linux arm64 原生运行验收](108-linux-arm64-runtime.md)、[T109 macOS 两种架构原生运行验收](109-macos-runtime.md)、[T110 Windows 两种架构原生运行验收](110-windows-runtime.md)

**What to build:** 发布负责人能从本票索引逐条检查 72 项原始验收判据、证据和支持范围，给出明确的发布判定及未结原因。

## 验收判据

- [ ] 逐项复核主责票与协作证据，核对正常、拒绝或故障和恢复分支。自动化回归、真实单机、独立多主机三层均按 §5.1 实测，不能以勾选代替证据。
- [ ] 核实 Linux amd64 完整单机、多主机、浏览器、故障恢复及 §5.2 判例，其他五个组合逐一核对原生运行。另查真实公网签发、入口信任和逐构建能力清单。
- [ ] 任一必测失败、跳过、缺证据、跨环境泄露、越权接管、旧身份仍能下发、错误版本、重复写入、恢复误判、入口结论冲突或既有功能回归均阻止发布。
- [ ] 仅当纯展示问题不影响环境识别、风险判断、实际结果或下一步时才可记录延期。逐平台、构建与组合只声明有证据的范围，保留待核实项和下一步。

## 规格验收与协作

- [ ] **最终验收** [12.03 构建](../spec.md#12-cli-与-web-兼容性)　运行 `make cross-build`，六个平台组合全部构建成功，并按下表实际运行。交叉编译本身只证明构建。
  - 协作票　[T97](97-replay-boundaries.md)、[T98](98-batch-parity.md)、[T99](99-caddy-compatibility.md)、[T100](100-shared-ca-rollback.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)、[T103](103-recovery-failures.md)、[T104](104-disaster-drill.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)、[T108](108-linux-arm64-runtime.md)、[T109](109-macos-runtime.md)、[T110](110-windows-runtime.md)

## 对应用户故事

- [故事 43](../spec.md#故障恢复与追溯)　作为发布负责人，我希望用相同的双入口场景、实际转发和独立重启证据核对各平台，以便只声明实测通过的支持范围。

## 开发顺序

- 发布判定，建议第 23 批。直接前置全部完成即可开始，无需等待整个上一批。
- 本票汇总发布依据，记录通过范围与未解决的阻断项。

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [5.2 完整判例](../spec.md#52-完整判例) · [5.3 十二组必测场景](../spec.md#53-十二组必测场景) · [5.4 发布判定](../spec.md#54-发布判定) · [6. 首版范围外](../spec.md#6-首版范围外) · [7.1 决策一致性检查](../spec.md#71-决策一致性检查) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [7.3 决策来源与验收索引](../spec.md#73-决策来源与验收索引) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)

## 72 项验收责任索引

每个编号链接至其最终验收责任票。按原文逐项复核，协作票记录在对应责任票内。

| 规格场景 | 判据与责任票 |
| --- | --- |
| [1. 首次启动与实例接管](../spec.md#1-首次启动与实例接管) | [01.01 → T33](33-remote-takeover.md) · [01.02 → T20](20-instance-preflight.md) · [01.03 → T27](27-authorized-takeover.md) |
| [2. 用户与权限](../spec.md#2-用户与权限) | [02.01 → T14](14-authorization-events.md) · [02.02 → T13](13-environment-roles.md) · [02.03 → T43](43-authorization-at-dispatch.md) · [02.04 → T14](14-authorization-events.md) |
| [3. 多环境隔离](../spec.md#3-多环境隔离) | [03.01 → T104](104-disaster-drill.md) |
| [4. Agent 接入与通信](../spec.md#4-agent-接入与通信) | [04.01 → T102](102-agent-resilience.md) · [04.02 → T102](102-agent-resilience.md) |
| [5. Host 与请求转发](../spec.md#5-host-与请求转发) | [05.01 → T44](44-domain-reservations.md) · [05.02 → T69](69-redirect-input.md) · [05.03 → T71](71-redirect-responses.md) · [05.04 → T70](70-redirect-cycle-preview.md) · [05.05 → T72](72-wildcard-handoff.md) · [05.06 → T73](73-batch-redirect-handoff.md) · [05.07 → T74](74-redirect-branches.md) · [05.08 → T46](46-custom-paths.md) · [05.09 → T52](52-forwarding-attribution.md) · [05.10 → T55](55-batch-service-references.md) · [05.11 → T58](58-extension-migration.md) · [05.12 → T71](71-redirect-responses.md) · [05.13 → T71](71-redirect-responses.md) · [05.14 → T71](71-redirect-responses.md) · [05.15 → T74](74-redirect-branches.md) · [05.16 → T74](74-redirect-branches.md) · [05.17 → T75](75-redirect-fragments.md) · [05.18 → T59](59-build-migration.md) |
| [6. HTTPS 与信任管理](../spec.md#6-https-与信任管理) | [06.01 → T99](99-caddy-compatibility.md) · [06.02 → T72](72-wildcard-handoff.md) · [06.03 → T66](66-acme-renewal.md) · [06.04 → T66](66-acme-renewal.md) · [06.05 → T99](99-caddy-compatibility.md) · [06.06 → T68](68-remote-certificate-repair.md) · [06.07 → T101](101-public-acme.md) |
| [7. 配置变更与并发](../spec.md#7-配置变更与并发) | [07.01 → T85](85-redirect-privacy.md) · [07.02 → T85](85-redirect-privacy.md) · [07.03 → T85](85-redirect-privacy.md) · [07.04 → T71](71-redirect-responses.md) · [07.05 → T97](97-replay-boundaries.md) · [07.06 → T73](73-batch-redirect-handoff.md) · [07.07 → T55](55-batch-service-references.md) · [07.08 → T56](56-batch-replay.md) · [07.09 → T56](56-batch-replay.md) · [07.10 → T98](98-batch-parity.md) · [07.11 → T97](97-replay-boundaries.md) · [07.12 → T78](78-drift-recovery.md) · [07.13 → T77](77-revision-equivalence.md) |
| [8. 原子生效与回滚](../spec.md#8-原子生效与回滚) | [08.01 → T100](100-shared-ca-rollback.md) · [08.02 → T100](100-shared-ca-rollback.md) · [08.03 → T67](67-https-rollback.md) · [08.04 → T103](103-recovery-failures.md) · [08.05 → T39](39-rollback-outcomes.md) |
| [9. 断线与独立重启](../spec.md#9-断线与独立重启) | [09.01 → T34](34-offline-reconciliation.md) · [09.02 → T102](102-agent-resilience.md) · [09.03 → T102](102-agent-resilience.md) · [09.04 → T102](102-agent-resilience.md) · [09.05 → T37](37-offline-emergency-recovery.md) · [09.06 → T35](35-startup-repair-retry.md) |
| [10. 换机与旧机处置](../spec.md#10-换机与旧机处置) | [10.01 → T80](80-instance-replacement.md) · [10.02 → T83](83-decommissioning-closure.md) · [10.03 → T83](83-decommissioning-closure.md) |
| [11. 审计与灾难恢复](../spec.md#11-审计与灾难恢复) | [11.01 → T85](85-redirect-privacy.md) · [11.02 → T87](87-audit-interruption.md) · [11.03 → T86](86-audit-visibility.md) · [11.04 → T89](89-audit-retention.md) · [11.05 → T92](92-material-retention.md) · [11.06 → T104](104-disaster-drill.md) |
| [12. CLI 与 Web 兼容性](../spec.md#12-cli-与-web-兼容性) | [12.01 → T105](105-engineering-regression.md) · [12.02 → T106](106-browser-acceptance.md) · [12.03 → T111](111-release-evidence.md) · [12.04 → T105](105-engineering-regression.md) |

## 推荐开发顺序

同批票可并行。实际开工以各票的直接前置为准，先验证条件写入、整版恢复、选证和存储。

| 批次 | 开发票 |
| --- | --- |
| 1 | [T01](01-caddy-conditional-write.md)、[T02](02-caddy-recovery-restart.md)、[T03](03-caddy-certificate-selection.md)、[T04](04-management-endpoint-isolation.md)、[T05](05-forwarding-error-evidence.md)、[T06](06-storage-durability.md)、[T07](07-proxy-server-command.md) |
| 2 | [T08](08-embedded-console.md)、[T09](09-initial-administrator.md) |
| 3 | [T10](10-user-sessions.md) |
| 4 | [T11](11-user-administration.md)、[T12](12-environment-workspace.md) |
| 5 | [T13](13-environment-roles.md)、[T20](20-instance-preflight.md)、[T24](24-not-found-preview.md) |
| 6 | [T14](14-authorization-events.md)、[T15](15-enrollment-credentials.md)、[T21](21-local-observations.md)、[T25](25-offline-host-commit.md)、[T60](60-staged-certificate-material.md) |
| 7 | [T16](16-agent-enrollment.md)、[T26](26-host-lifecycle.md)、[T27](27-authorized-takeover.md)、[T76](76-host-history.md)、[T90](90-consistent-backup.md) |
| 8 | [T17](17-agent-activation.md)、[T28](28-unresolved-local-write.md)、[T29](29-runtime-verification.md)、[T53](53-host-batch.md)、[T69](69-redirect-input.md)、[T91](91-key-rotation.md)、[T93](93-restore-generation.md) |
| 9 | [T18](18-agent-renewal-revocation.md)、[T22](22-agent-polling.md)、[T30](30-recovery-materials.md)、[T70](70-redirect-cycle-preview.md)、[T94](94-restore-authorization.md) |
| 10 | [T19](19-agent-ca-migration.md)、[T23](23-on-demand-diagnostics.md)、[T31](31-independent-startup.md)、[T32](32-execution-permit.md)、[T38](38-automatic-rollback.md)、[T44](44-domain-reservations.md) |
| 11 | [T33](33-remote-takeover.md)、[T36](36-startup-file-anomaly.md)、[T40](40-manual-retry-rollback.md)、[T45](45-http-websocket.md)、[T61](61-existing-certificate.md) |
| 12 | [T34](34-offline-reconciliation.md)、[T39](39-rollback-outcomes.md)、[T41](41-disable-environment.md)、[T42](42-management-path-switch.md)、[T46](46-custom-paths.md)、[T49](49-backend-tls.md)、[T62](62-endpoint-verification.md)、[T71](71-redirect-responses.md) |
| 13 | [T35](35-startup-repair-retry.md)、[T43](43-authorization-at-dispatch.md)、[T47](47-request-conditions.md)、[T51](51-backend-health.md)、[T54](54-shared-backends.md)、[T63](63-certificate-replacement.md)、[T65](65-automatic-https.md)、[T79](79-unbind-rebind.md) |
| 14 | [T37](37-offline-emergency-recovery.md)、[T48](48-forwarding-rewrite.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T64](64-backend-trust-ca.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)、[T84](84-environment-deletion.md) |
| 15 | [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T73](73-batch-redirect-handoff.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md) |
| 16 | [T52](52-forwarding-attribution.md)、[T59](59-build-migration.md)、[T75](75-redirect-fragments.md)、[T80](80-instance-replacement.md)、[T87](87-audit-interruption.md)、[T92](92-material-retention.md)、[T98](98-batch-parity.md) |
| 17 | [T81](81-traffic-cutover.md)、[T82](82-former-instance-materials.md)、[T85](85-redirect-privacy.md)、[T88](88-emergency-access-restriction.md)、[T99](99-caddy-compatibility.md)、[T100](100-shared-ca-rollback.md)、[T103](103-recovery-failures.md) |
| 18 | [T83](83-decommissioning-closure.md) |
| 19 | [T89](89-audit-retention.md)、[T95](95-restore-agent-trust.md) |
| 20 | [T96](96-environment-unfreeze.md) |
| 21 | [T97](97-replay-boundaries.md)、[T104](104-disaster-drill.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md) |
| 22 | [T108](108-linux-arm64-runtime.md)、[T109](109-macos-runtime.md)、[T110](110-windows-runtime.md) |
| 23 | T111 本票 |
