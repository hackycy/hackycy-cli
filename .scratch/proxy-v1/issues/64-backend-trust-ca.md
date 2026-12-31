# 64: 后端信任 CA 与新旧信任过渡

**Status:** ready-for-agent

**Blocked by:** [T49 HTTPS 后端与服务名称验证](49-backend-tls.md)、[T54 显式共享、修改与改回独立地址](54-shared-backends.md)、[T60 临时证书材料加密上传与到期清理](60-staged-certificate-material.md)

**What to build:** 管理员可维护独立后端信任 CA，让引用目标从旧 CA 平稳过渡到新旧并存再到仅新 CA。

## 验收判据

- [ ] 允许编辑者按权限选用本环境信任资源，只有管理员可更换 CA 集合，列出全部 Host、默认去向、路径及停用引用并确认。
- [ ] 按原资源新版本引用受管文件，分别使用旧链和新链核对三个阶段，未引用目标的信任及对外证书选择不改变。
- [ ] 仍核验名称和有效期，不允许跳过 TLS。材料应用错误按运行必查项处理，后端 TLS 故障保留供归因的分位置证据。
- [ ] 有配置引用时禁止删除，拒绝或部署失败无部分更新，旧材料仍可用于经核实的恢复。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。
- **协作取证** [06.06 换证与信任过渡](../spec.md#6-https-与信任管理)，由 [T68](68-remote-certificate-repair.md) 负责整项验收。
- **协作取证** [08.01 首次失败](../spec.md#8-原子生效与回滚)，由 [T100](100-shared-ca-rollback.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 14 批。可并行的同批票有 [T37](37-offline-emergency-recovery.md)、[T48](48-forwarding-rewrite.md)、[T55](55-batch-service-references.md)、[T57](57-restricted-native-options.md)、[T66](66-acme-renewal.md)、[T67](67-https-rollback.md)、[T72](72-wildcard-handoff.md)、[T77](77-revision-equivalence.md)、[T84](84-environment-deletion.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T68](68-remote-certificate-repair.md)

## 规格与决策来源

- 规格　[4.8 Host 与资源归属](../spec.md#48-host-与资源归属) · [4.10 反向代理](../spec.md#410-反向代理) · [4.12 HTTPS 证书与后端信任 CA](../spec.md#412-https-证书与后端信任-ca) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.16 运行验证与整版恢复](../spec.md#416-运行验证与整版恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D10 Host 与转发](../../proxy-control-plane/issues/10-route.md#answer) · [D11 证书与信任](../../proxy-control-plane/issues/11-certificate.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
