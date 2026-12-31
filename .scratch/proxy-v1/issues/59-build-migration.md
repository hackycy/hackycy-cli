# 59: 构建升级与生成器迁移

**Status:** ready-for-agent

**Blocked by:** [T51 主被动健康检查与逐位置观测](51-backend-health.md)、[T58 共享迁移、完整复制及级联删除](58-extension-migration.md)

**What to build:** 升级或更换实际构建前，管理员可预览整份期望的兼容性与生成差异，决定是否接受实质迁移。

## 验收判据

- [ ] 在线核对实际构建，离线沿用最近确认，解绑保留原目标且可改选已验证构建，重绑或换机时按实际能力复核。
- [ ] 逐项校验字段范围、正则捕获、引用和隔离，再校验完整 JSON 及受管文件。静态失败拒绝保存，实例侧前提不足保留已存目标并阻止应用。
- [ ] 无实质变化保留运行内容，原生字段转为结构化后保值并展示结果。实质迁移由环境管理员确认后产生新版本，记录前后生成器与构建。
- [ ] 中断或不兼容保留历史及差异。复验受限字段、连接与健康检查隔离、错误回到业务位置，旧版恢复不得静默生成另一份内容。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.18 受限扩展与隔离](../spec.md#5-host-与请求转发)　逐项测五个受限字段的上下限、越界、单位、归属、重复键、冲突及 `flush_interval` 特例。编辑者正常修改保留扩展，复制说明省略影响，管理员完整复制须确认。普通表单、预览、查询、错误和记录不暴露原生细节，编译错误定位回 Host 字段。用受控测试地址检查业务请求和健康检查均不能到达管理端点，包括域名解析后的目标。升级产生实质变化，未确认迁移前运行配置不变。
  - 协作票　[T04](04-management-endpoint-isolation.md)、[T45](45-http-websocket.md)、[T49](49-backend-tls.md)、[T51](51-backend-health.md)、[T57](57-restricted-native-options.md)、[T58](58-extension-migration.md)
- **协作取证** [06.05 构建组合](../spec.md#6-https-与信任管理)，由 [T99](99-caddy-compatibility.md) 负责整项验收。

## 开发顺序

- 功能开发，建议第 16 批。可并行的同批票有 [T52](52-forwarding-attribution.md)、[T75](75-redirect-fragments.md)、[T80](80-instance-replacement.md)、[T87](87-audit-interruption.md)、[T92](92-material-retention.md)、[T98](98-batch-parity.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T99](99-caddy-compatibility.md)、[T105](105-engineering-regression.md)、[T106](106-browser-acceptance.md)、[T107](107-cross-build.md)

## 规格与决策来源

- 规格　[4.10 反向代理](../spec.md#410-反向代理) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [4.14 配置适配器与受限原生配置](../spec.md#414-配置适配器与受限原生配置) · [4.20 持久化与主控备份恢复](../spec.md#420-持久化与主控备份恢复) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D12 配置适配器](../../proxy-control-plane/issues/12-advanced.md#answer) · [D13 原子生效与回滚](../../proxy-control-plane/issues/13-atomic.md#answer) · [D16 持久化与恢复](../../proxy-control-plane/issues/16-persistence.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
