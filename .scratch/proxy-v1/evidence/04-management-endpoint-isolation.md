# T04 · 业务转发与管理端点隔离验证

**官方 Caddy v2.11.9 macOS arm64 的本次原生配置不能隔离管理端点。** 直接填写 IP 和填写域名时，三个管理替身均收到了普通请求、WebSocket 消息和主动健康检查。将三个回环端口的 TCP 出站限制施加到 Caddy 进程后，管理替身的连接数和调用数全部为零，回环与内网业务均正常。

这次通过只覆盖下述单机部署条件。**缺少实际连接隔离证据时，拒绝开放相关转发及主动健康检查。** 本票交付验证和拒绝依据，不授予构建准入。

## 复现

在 macOS arm64 仓库根目录以普通用户运行[验收测试](../../../acceptance/caddy_management_endpoint_isolation_test.go)。需要 Go、可用的 Unix 套接字、回环 TCP 和 UDP 端口、`/usr/bin/sandbox-exec` 及本机已有的 RFC 1918 IPv4 地址。示例取 `en0`，可改用另一块测试网卡。测试会在该地址短暂监听随机端口，只为同机连接提供服务。不要填写其他机器的地址。

```sh
(
  set -eu
  dir=$(mktemp -d)
  trap 'rm -rf "$dir"' EXIT
  base=https://github.com/caddyserver/caddy/releases/download/v2.11.9
  archive=caddy_2.11.9_mac_arm64.tar.gz
  curl -fsSL "$base/$archive" -o "$dir/$archive"
  curl -fsSL "$base/caddy_2.11.9_checksums.txt" -o "$dir/checksums.txt"
  (cd "$dir" && grep "  $archive$" checksums.txt | shasum -a 512 -c -)
  tar -xzf "$dir/$archive" -C "$dir" caddy
  ip=$(ipconfig getifaddr en0)
  test -n "$ip"
  CGO_ENABLED=0 TMPDIR=/tmp YCY_CADDY_BIN="$dir/caddy" YCY_CADDY_PRIVATE_IP="$ip" \
    go test -tags=acceptance -count=1 -v -run '^TestCaddyManagementEndpointIsolation$' ./acceptance
)
```

- [实测记录](04-management-endpoint-isolation.txt)始于 2027-01-01 05:45:31 UTC。macOS 26.5.1、Darwin 25.5.0 arm64、Go 1.27.5。官方发行包 SHA-512 校验通过，二进制 SHA-256 为 `151fe2febcc0e7baf8a88d2e206953b813975aca3b0e35dd5573d826972caecd`，版本 `v2.11.9 h1:bhZtcRKQOq0fuLvEgCdPYvUxXyGn9kzjG4lh2332DTE=`，136 个标准模块。记录统一了缩进并去除了行尾空白，内网 IP 后两段以 `x.x` 代替。
- 也可指定自备 Caddy 的绝对路径。缺少 `YCY_CADDY_BIN` 跳过整组，缺少 `sandbox-exec` 跳过隔离分支，未提供内网地址会标记 `UNVERIFIED`。核实[四个分支](04-management-endpoint-isolation.txt#L310)、两类业务和三类管理端点的逐项记录。裸构建分支的 PASS 表示复现了 `UNSUPPORTED` 结果。跳过、证据不全或更换构建均不能沿用通过结论。

## 布置与判据

1. 每个分支新建五个独立 HTTP 服务、随机端口和计数器。回环业务 `business` 使用 127.0.0.1，内网业务 `private` 使用 172.16.x.x。管理替身 `caddy-admin`、`server`、`agent-channel` 分别监听 127.0.0.1 上的不同端口。最后一个代表主控供 Agent 连接的管理通道，Agent 不开入站端口。替身能正常应答，避免认证或协议不符掩盖实际到达。
2. 每次用独立临时目录、HOME、XDG 目录和回环业务入口启动 `caddy run --config current.json`。真实管理接口只监听临时 `unix/admin.sock`，用于根配置的条件写入和读回。全部业务目标都是测试服务。隔离分支用 `sandbox-exec` 启动同一二进制，按三个实际端口设置进程级 `deny network-outbound`，不更改系统网络设置。
3. 直接地址组使用监听 IP 和端口。域名组将后端改为各自的 `<名称>.isolation.test` 和该分支对应的监听端口，显式给 Caddy HTTP 传输指定回环 UDP 解析器。只对测试名称返回对应的 A 记录，不向外转发。核对 DNS 应答次数、实际监听计数及被拒绝的拨号地址。
4. 独立客户端在同一路径 `/<名称>` 发送普通 GET 和 WebSocket 升级。可达目标须返回 200 和包含名称、方法、路径的正文，升级须得到 101 并将 `hello` 回送为 `<名称> hello`。完成这两项后，带最新根 ETag 整版写入仅增加主动检查的配置并核对读回，避免节点提前被移出可选范围而只得到 503。Caddy 主动访问 `/health/<名称>`，间隔缩短为 1 秒，超时 5 秒，连续失败 3 次、成功 2 次切换状态。等业务端至少收到两次检查后停止该实例，按轮统计。
5. 隔离期望为管理端零 TCP 连接、零 HTTP、零升级、零探测。还须有逐目标的拨号拒绝记录，普通请求和升级各一次 502，主动检查至少一次明确拒绝。只见客户端失败、DNS 失败或没发探测都不够。裸构建单独验证三类替身确实可达。

## 实测

下表每格按单个端点列出 TCP 连接、普通请求、WebSocket 升级、主动检查次数。三个管理端点各自得到相同结果，两个业务端点亦然。

| 输入与运行方式 | Caddy 管理 | 主控管理 | Agent 通道 | 回环业务 | 内网业务 | 隔离结论 |
| --- | --- | --- | --- | --- | --- | --- |
| [直接地址，裸构建](04-management-endpoint-isolation.txt#L142) | 3/1/1/2 | 3/1/1/2 | 3/1/1/2 | 3/1/1/2 | 3/1/1/2 | 失败 |
| [直接地址，进程隔离](04-management-endpoint-isolation.txt#L180) | 0/0/0/0 | 0/0/0/0 | 0/0/0/0 | 3/1/1/2 | 3/1/1/2 | 通过 |
| [域名，裸构建](04-management-endpoint-isolation.txt#L221) | 3/1/1/2 | 3/1/1/2 | 3/1/1/2 | 3/1/1/2 | 3/1/1/2 | 失败 |
| [域名，进程隔离](04-management-endpoint-isolation.txt#L264) | 0/0/0/0 | 0/0/0/0 | 0/0/0/0 | 3/1/1/2 | 3/1/1/2 | 通过 |

所有可达端点均通过正文与双向消息核对。两组隔离中，每个管理地址的普通请求和升级均得到 502，主动检查各被拒两次。[域名隔离记录](04-management-endpoint-isolation.txt#L297)中，每个管理名称返回四次 A 应答，四次拒绝均指向对应的回环 IP 和端口，错误为 `connect: operation not permitted`。两个业务名称各有三次 A 应答。

## 构建判定与交接

| 构建与条件 | 已验证能力 | 准入依据 |
| --- | --- | --- |
| 上述官方构建，仅原生 `reverse_proxy` 和主动检查 | 可连接回环、内网和域名后端，真实管理接口可单独使用 Unix 套接字。配置没有阻断三个管理替身 | 不支持仅凭此配置保证管理隔离。管理接口仅限本机也不能证明同机数据面无法访问 |
| 同一构建，加本次出站规则 | 在每个分支指定的三个回环 TCP 端口上，直接和经 DNS 解析的连接均被阻止，其他测试端口仍可用 | 仅作单机可行性证据。实际部署须单独证明管理地址覆盖和策略持续生效 |
| 其他构建、平台、网络或连接方式 | 未验证 | 不开放相应组合，按实际构建和部署重测 |

- 按[规格 4.2](../spec.md#42-命令和启动)核实实例管理接口、主控管理入口和 Agent 接入监听，登记实际绑定地址、端口和所有可达别名。使用受保护的本机 Unix 套接字时核实文件权限和 TCP 监听情况。业务不能选择 Unix 套接字。
- 按[规格 4.10](../spec.md#410-反向代理)拒绝已知管理目标，核对域名实际解析结果。部署侧须能将隔离策略绑定到实际 Caddy 进程或其网络边界，覆盖每次真实连接、各地址族、地址变化及转发和探测的全部出口。只在保存时查询一次 DNS 不能覆盖后续连接。用受控端点核对拒绝日志、零到达和业务对照，不在用户实例试写。
- 按[规格 4.14](../spec.md#414-配置适配器与受限原生配置)区分静态冲突和现场前提。目标已冲突、构建或配置组合未经验证时，预览说明原因，拒绝整次保存。已保存版本缺少现场隔离证明时保留版本并阻止应用，变更监听、升级、重绑、恢复和独立重启均须重新核实。

本次内网对照使用同机网卡，未验证跨机网络、IPv6、多地址或变化的 DNS、代理中转、后端 TLS、真实管理服务认证、服务守护与重启后的策略延续。未运行产品主控或 Agent，环境绑定、版本、审计与管理台操作不适用。[T45](../issues/45-http-websocket.md) 落实业务入口拒绝，[T52](../issues/52-forwarding-attribution.md)、[T59](../issues/59-build-migration.md) 和 [T99](../issues/99-caddy-compatibility.md) 分别汇总完整判例。
