# 99: Caddy 全部必测组合兼容性验收

**Status:** ready-for-agent

**Blocked by:** [T48 路径改写、查询与请求头处理](48-forwarding-rewrite.md)、[T59 构建升级与生成器迁移](59-build-migration.md)、[T66 部分就绪、失败重试与独立续期](66-acme-renewal.md)、[T68 远端材料交付与证书文件异常修复](68-remote-certificate-repair.md)、[T72 精确例外、通配符接手与待签发查环](72-wildcard-handoff.md)

**What to build:** 逐个候选构建验证 §4.14 的全部必测组合，交付实测能力清单、组合限制与失败复现，供接管和保存准入使用。

## 验收判据

- [ ] 记录构建身份、模块、平台、离线域名资料版本、独立实例和测试域名。复核根读写、端口、拒绝后旧服务、整版恢复和受管文件启动证据。
- [ ] 已有通配与自动精确名重叠时分别在签发前后验证，另测停用自动 Host 仍续期、仅 HTTP 精确项不落 HTTPS 通配、关闭强制后双协议。
- [ ] 验证 HTTPS 重定向和返回 404 不触达后端，已有证书更新实际出新证、后端 CA 只影响引用范围，改写及受限设置不改变选证、文件或 TLS 校验。
- [ ] 本机新握手、主控入口信任和外部业务证据分别记录。缺证据或失败的组合不得开放，列为发布缺口，不在用户实例试写。
- [ ] 将实测记录与平台、构建、前置、操作、故障时点、各方预期、禁止行为及结果关联。缺证据和跳过单列，不能记为通过。

## 规格验收与协作

- [ ] **最终验收** [06.01 离线筛选与覆盖](../spec.md#6-https-与信任管理)　记录离线筛选资料版本。用 `git.intra`、`co.uk`、`app.example.com` 和通配符验证不能选自动申请，用有权使用的公网精确名验证 DNS 暂不可达仍可保存。用 `bücher.example` 和对应的 ASCII SAN 核对已有证书覆盖、实际选证与预览。证书缺少任一声明的覆盖时定位域名与证书选择，拒绝整批。
  - 协作票　[T44](44-domain-reservations.md)、[T60](60-staged-certificate-material.md)、[T61](61-existing-certificate.md)、[T62](62-endpoint-verification.md)、[T65](65-automatic-https.md)
- [ ] **最终验收** [06.05 构建组合](../spec.md#6-https-与信任管理)　每个候选构建逐项实测 4.14 中的组合。直达当前实例用指定 SNI 全新握手，另从指定位置按域名验证入口信任并请求业务。精确域名待签发时不得借通配符证书或降级，签发后选自己的证书。仅 HTTP 精确 Host 不落入 HTTPS 通配符，关闭强制跳转后验证双协议。未通过的组合不开放。
  - 协作票　[T01](01-caddy-conditional-write.md)、[T02](02-caddy-recovery-restart.md)、[T03](03-caddy-certificate-selection.md)、[T04](04-management-endpoint-isolation.md)、[T05](05-forwarding-error-evidence.md)、[T48](48-forwarding-rewrite.md)、[T59](59-build-migration.md)、[T61](61-existing-certificate.md)、[T62](62-endpoint-verification.md)、[T63](63-certificate-replacement.md)、[T64](64-backend-trust-ca.md)、[T65](65-automatic-https.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T68](68-remote-certificate-repair.md)、[T72](72-wildcard-handoff.md)。T67 可提供复核证据，本票可独立复测，不增加前置。
- **协作取证** [12.03 构建](../spec.md#12-cli-与-web-兼容性)，由 [T111](111-release-evidence.md) 负责整项验收。

## 开发顺序

- 集成验收，建议第 17 批。可并行的同批票有 [T81](81-traffic-cutover.md)、[T82](82-former-instance-materials.md)、[T85](85-redirect-privacy.md)、[T88](88-emergency-access-restriction.md)、[T100](100-shared-ca-rollback.md)、[T103](103-recovery-failures.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T111](111-release-evidence.md)

## 规格与决策来源

- 规格　[4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.10 反向代理](../spec.md#410-反向代理) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [7.2 实施时仍须落实的细节](../spec.md#72-实施时仍须落实的细节) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D02 Caddy 证据](../../proxy-control-plane/issues/02-caddy-evidence.md#answer) · [D04 转发与签发调研](../../proxy-control-plane/issues/04-site-evidence.md#answer) · [D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [转发与自动 HTTPS 调研](../../proxy-control-plane/research/site-tls.md)。调研仅说明证据范围，兼容性由独立实例实测判定。
