# 73: 同批消除跳转循环与域名交接

**Status:** ready-for-agent

**Blocked by:** [T53 多 Host 清单与原子提交](53-host-batch.md)、[T72 精确例外、通配符接手与待签发查环](72-wildcard-handoff.md)

**What to build:** 用户可将单项删除成环的输入带入批量清单，同时修正跳转，用一个版本完成域名交接。

## 验收判据

- [ ] 撤下并重新加入删除项，实测提交前配置不变。预览展示接手来源、精确例外、前后选证、目标和两项独立确认。
- [ ] 两种动作顺序分别提交，核对同名 308 后保留原路径和查询的 307 指向外部目标，逐跳关闭自动跟随查 Location。
- [ ] 另以 A 到 B 到 C、C 返回 404 为起点。单改 B 到 A 拒绝，同批改 A 到 C 后允许 B 到 A 到 C，回读与实际请求一致。
- [ ] 域名冲突时全拒绝无残留，成功只建一版一个操作，重送仍关联原结果，审计能追溯两个 Host。
- [ ] 管理台与直接 API 按当前权限核对同一结果，补齐涉及的 OpenAPI 3.1 契约及自动化用例，脚本无需浏览器或 SSE 即可查询。
- [ ] 核对本票涉及的成功、拒绝及中断证据。按 §4.19 在写入前脱敏，需留痕的变更与审计共同提交，执行方的本机记录单独核实。
- [ ] 用甲乙同名对象检查环境隔离。按适用范围验证乙可独立访问与提交，全局限制期间单独核对已有转发和恢复后的行为。

## 规格验收与协作

- [ ] **最终验收** [05.06 同批删除与修正跳转](../spec.md#5-host-与请求转发)　从单删成环的预览保留输入转入「批量变更」。在清单中撤下再加入删除项，核对保存前配置未变。同批把通配符改为强制 HTTPS，并以保留路径和查询的 307 跳往 `https://new.example.net/`。核对精确例外、接手来源、前后选证及目标。同一规则可按完整来源范围合并同类确认，两类风险须分别确认，另一规则或目标不能沿用。按两种动作顺序复现。生效后关闭自动跟随，分别验证 `http://app.example.com/docs?id=7` 的同名 308 和 HTTPS 的 307，最终 `Location` 为 `https://new.example.net/docs?id=7`。
  - 协作票　[T53](53-host-batch.md)、[T71](71-redirect-responses.md)、[T72](72-wildcard-handoff.md)
- [ ] **最终验收** [07.06 最终状态查环](../spec.md#7-配置变更与并发)　从同一环境版本开始，先用 `POST /hosts/batch/preview` 预览，再向 `POST /hosts/batch` 提交。让其中一项违反域名占用规则，验证整批拒绝、无部分对象或新版本，现场不变。再用两个完整 Host 的修改验证最终状态校验。初始跳转链为 A → B → C，C 直接返回 404。单改 B 跳往 A 会成环，同批把 A 改为跳往 C 并让 B 跳往 A 则可提交。两种提交顺序分别从相同前置状态复现，预览和实际去向均为 B → A → C，各只产生一个版本和一个变更操作，审计能查到两个 Host 的变化。同键重送仍返回原结果。
  - 协作票　[T53](53-host-batch.md)、[T70](70-redirect-cycle-preview.md)、[T71](71-redirect-responses.md)
- **协作取证** [07.01 完整网址与摘要](../spec.md#7-配置变更与并发)，由 [T85](85-redirect-privacy.md) 负责整项验收。
- **协作取证** [07.10 双入口取证](../spec.md#7-配置变更与并发)，由 [T98](98-batch-parity.md) 负责整项验收。
- **协作取证** [11.01 跳转与样例留存](../spec.md#11-审计与灾难恢复)，由 [T85](85-redirect-privacy.md) 负责整项验收。

## 对应用户故事

- [故事 21](../spec.md#配置提交与访问)　作为配置编辑者，我希望把单项冲突转入批量变更，以便同时释放域名、交接引用并消除跳转循环。

## 开发顺序

- 功能开发，建议第 15 批。可并行的同批票有 [T50](50-node-selection.md)、[T56](56-batch-replay.md)、[T58](58-extension-migration.md)、[T68](68-remote-certificate-repair.md)、[T74](74-redirect-branches.md)、[T78](78-drift-recovery.md)、[T86](86-audit-visibility.md)、[T101](101-public-acme.md)、[T102](102-agent-resilience.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T85](85-redirect-privacy.md)、[T98](98-batch-parity.md)

## 规格与决策来源

- 规格　[4.6 管理台](../spec.md#46-管理台) · [4.9 域名占用与访问入口](../spec.md#49-域名占用与访问入口) · [4.11 重定向与请求匹配预览](../spec.md#411-重定向与请求匹配预览) · [4.13 预览确认与批量变更](../spec.md#413-预览确认与批量变更) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer) · [D21 业务跳转](../../proxy-control-plane/issues/21-redirect.md#answer) · [D22 域名与入口](../../proxy-control-plane/issues/22-entry-identity.md#answer) · [D23 批量变更](../../proxy-control-plane/issues/23-host-batch.md#answer) · [D24 逐跳预览与披露](../../proxy-control-plane/issues/24-redirect-preview.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
