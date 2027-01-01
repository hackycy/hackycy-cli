# 08: 独立内嵌管理台与同源访问

**Status:** done

**Blocked by:** [T07 proxy 命令组与主控前台运行](07-proxy-server-command.md)

**What to build:** 同一 ycy 二进制可在主控入口提供独立 React 页面。开发模式与生产模式能从相同的页面范围访问用户协议。

## 验证结果

[复现步骤与范围](../evidence/08-embedded-console.md) · [专项记录](../evidence/08-embedded-console.txt) · [入口与开发说明](../../../pkg/cmd/proxy/server/README.md)

macOS arm64 已验证开发转发、三页面构建与缺页拒启、主控深链与进程中断恢复。用户会话和实际通知由 T10、T14 继续实现。Linux amd64 完整浏览器验收由 T106 汇总。

## 验收判据

- [x] 扩展 Vite 多页面、开发模式、生产清单、动态资源图及 Go 嵌入校验，使用已有共享控件和 Vitest，运行期无需 Node.js。
- [x] 按 diff 的处理器与监听分离方式，先分发用户 API、SSE，再匹配资源，仅合法页面 GET/HEAD 返回管理台。未知路径、缺失资源、协议错误和错误方法保持原结果。
- [x] 开发转发保留同源和 CSRF 约束，核验深链、页面 no-store、版本资源 immutable、MIME、CSP、no-referrer 和 nosniff。
- [x] 扩展普通与验收包清单及 Web 消费者检查，静态检查无业务实现。缺任一必需页面时统一校验失败，fs 与 diff 路由矩阵保持通过。
- [x] 通过组装后的程序或部署侧入口测试成功、失败和中断，核对退出或恢复后的可观察结果，敏感值不进入常规输出与日志。

## 规格验收与协作

- **协作取证** [12.01 工程回归](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。
- **协作取证** [12.02 浏览器](../spec.md#12-cli-与-web-兼容性)，由 [T106](106-browser-acceptance.md) 负责整项验收。
- **协作取证** [12.04 进程行为](../spec.md#12-cli-与-web-兼容性)，由 [T105](105-engineering-regression.md) 负责整项验收。

只交付本票覆盖的行为与证据。完整判例由对应责任票汇总，不等待下游结票。

## 开发顺序

- 功能开发，建议第 2 批。可并行的同批票有 [T09](09-initial-administrator.md)。直接前置全部完成即可开始，无需等待整个上一批。
- 直接后续票　[T10](10-user-sessions.md)

## 规格与决策来源

- 规格　[4.1 工程接入与职责](../spec.md#41-工程接入与职责) · [4.2 命令和启动](../spec.md#42-命令和启动) · [4.6 管理台](../spec.md#46-管理台) · [4.7 用户 API](../spec.md#47-用户-api) · [5.1 测试入口和证据](../spec.md#51-测试入口和证据)
- 原始 Answer　[D06 运行与独立重启](../../proxy-control-plane/issues/06-runtime.md#answer) · [D17 用户 API](../../proxy-control-plane/issues/17-api.md#answer) · [D18 管理台](../../proxy-control-plane/issues/18-console.md#answer) · [D19 验收交接](../../proxy-control-plane/issues/19-handoff.md#answer)
- [领域词汇表](../../../GLOSSARY.md) · [决策地图](../../proxy-control-plane/map.md) · [首版范围外](../spec.md#6-首版范围外)
- [工程边界](../../../skills/hackycy-engineering/references/architecture.md)
- [管理台交互原型](../../proxy-control-plane/prototype/console.html)仅参考 A 单页表单，演示数据不作产品验收依据。
