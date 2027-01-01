# T05 · Caddy 转发错误与单路径归因验证

**本次可以定位到共享后端服务的信任 CA 版本。** V11 移除 CA 1 后，`catalog` 仍从节点二得到 200，`orders` 连续两次在节点一验证证书时得到 502。两次都没有进入业务处理器。同一节点、名称和叶证书用 V10 的 CA 文件验证成功，用 V11 验证失败。移除 `orders` 自己的成功对照后，仍可确认 TLS 失败，变更归因记为**未知**。

结论只覆盖本次单机串行实验。状态码本身不能判定来源。没有可关联的来源证据时显示**来源未知**，没有业务请求时显示**未验证**。不据此开放构建、启用回滚或判定整版恢复成功。

## 复现

在 macOS arm64 仓库根目录运行[验收测试](../../../acceptance/caddy_forwarding_error_evidence_test.go)。需要 Go、临时目录、Unix 套接字和空闲回环端口。全部请求、证书和故障均由测试生成，勿改为用户实例。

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
  CGO_ENABLED=0 TMPDIR=/tmp YCY_CADDY_BIN="$dir/caddy" \
    go test -tags=acceptance -count=1 -v -run '^TestCaddyForwardingErrorEvidence$' ./acceptance
)
```

- [脱敏记录](05-forwarding-error-evidence.txt)对应提交 `6e20d5c` 的测试行号，始于 2027-01-01 06:00:18 UTC，统一了缩进并清理了行尾空白。macOS 26.5.1、Darwin 25.5.0 arm64、Go 1.27.5。官方发行包 SHA-512 校验通过，Caddy 二进制 SHA-256 为 `151fe2febcc0e7baf8a88d2e206953b813975aca3b0e35dd5573d826972caecd`，版本 `v2.11.9 h1:bhZtcRKQOq0fuLvEgCdPYvUxXyGn9kzjG4lh2332DTE=`，136 个标准模块。
- 可指定其他已核验的 Caddy 绝对路径。没有 `YCY_CADDY_BIN` 会跳过整组。核对[三个分支](05-forwarding-error-evidence.txt#L271)均执行通过。重新运行时端口、PID、指纹、错误 ID、哈希选点样例和时间会变化。
- 每个分支单独启动 `caddy run --config current.json`，隔离 HOME、XDG 目录及 `unix/admin.sock`，关闭配置自动保存和隐式 HTTPS。管理端读回比对全量原生 JSON，重载携根 ETag 整版替换并再读回。业务客户端单独直连回环 HTTP 入口，指定 Host `shop.forwarding.test`。下文的节点端口均位于 127.0.0.1。

## 如何判断来源

唯一 Host 的 ID 为 `shop`。匹配 Host 和路径后，`log_append` 标记路径局部 ID 和目标 ID。升级头只映射为请求类别。去掉路径前缀再转发，记录所选节点 `http.reverse_proxy.upstream.hostport`、后端状态 `http.reverse_proxy.status_code`、对外状态、Unix 秒时间戳和耗时。记录中 `upstream_status=0` 表示未取得后端响应状态，空节点表示未取得拨号地址。两者单独出现都不足以证明代理错误。

Caddy 的日志过滤器在输出前删除 `request` 和 `resp_headers`，测试逐条检查。客户端在内存中比对正文、改写后 URI 和双向消息。只保留受控配置、标识、阶段、计数和核验结果，错误文本仅用于识别已知原因。记录不保存访客原始 URI、查询、头值、正文、消息或私钥。

本次每次只挂起一个业务请求。出现 `http.log.error` 时，核对错误 ID、原因、状态和时间顺序，再与本次 `http.log.access` 的位置、节点及后端状态交叉验证。**未证明并发下两条日志能唯一配对**。错误 ID 只见于错误事件，不能用日志相邻、相近时间或相同状态推断并发请求的对应关系。证据缺失、互相矛盾或无法唯一关联时保留未知。

### 同码业务响应与代理失败

[实例 45662](05-forwarding-error-evidence.txt#L252)，入口 62425，`shop / orders` 的目标 `single` 只有节点 62424。关闭主动检查，开启 30 秒内累计 3 次失败的被动检查，等待响应头上限 250 ms。

| 操作与期望 | 客户端、Caddy 与后端实测 | 判定 |
| --- | --- | --- |
| 后端依次返回 502、503、504，均须保留业务内容 | [三个状态](05-forwarding-error-evidence.txt#L255)分别等于后端状态，有节点，无代理错误事件，每份正文均与对应的后端内容逐字节一致 | 后端业务响应，均不计代理错误 |
| 后端收到一次请求后不发响应头，期望 504 | [251.586 ms](05-forwarding-error-evidence.txt#L259)，有节点，无后端状态，错误匹配 `timeout awaiting response headers` | 代理等待响应超时 |
| 停止该后端，再发两次，期望两次 502 | [两次均选 62424](05-forwarding-error-evidence.txt#L260)，拨号地址一致，错误均匹配 `connection refused`，无后端状态 | 代理连接失败 |
| 上述三次传输失败后再请求，期望 503 | [无所选节点](05-forwarding-error-evidence.txt#L262)，错误匹配 `no upstreams available` | 唯一节点已达到被动检查阈值，选点失败 |
| 从上述七条观测中隐去后端状态和错误事件 | [七条来源和阶段均为 unknown](05-forwarding-error-evidence.txt#L263) | 来源未知，不计代理错误 |

### 重载时的 WebSocket

[实例 45660](05-forwarding-error-evidence.txt#L142)，入口 62379。两条路径最初都连向 62378。保持回声服务在线，客户端先在 `orders` 升级并交换消息，只把 `orders` 的拨号地址改到已释放的 62384，保留 `catalog`。不设置延迟关闭。

| 观测对象与期望 | 实测 |
| --- | --- |
| 旧连接可能随重载断开，不能算新升级失败 | [重载前](05-forwarding-error-evidence.txt#L145)已获 101 并核对回声。[重载时](05-forwarding-error-evidence.txt#L177)访问记录仍为后端 101，重载后客户端读到 EOF。旧流关闭单列 |
| 同位置新升级失败一次 | [新客户端握手遭拒](05-forwarding-error-evidence.txt#L179)，Caddy 选 62384，拨号被拒，502，无后端状态 |
| 另一位置独立升级成功 | [catalog](05-forwarding-error-evidence.txt#L180) 选 62378，101 且双向消息正确。`orders` 的新升级连接失败计数仍为 1，不足两次 |

### 共享后端信任 CA 的单路径归因

[实例 45661](05-forwarding-error-evidence.txt#L184)，入口 62391。两条路径复用 `shared`，依次配置节点一 62389、节点二 62390。节点分别由 CA 1、CA 2 签发，服务名均为 `service.forwarding.test`。关闭主被动检查、重试、后端连接复用和 TLS 会话票据。按改写后的 URI 哈希分配，先用真实响应校准样例，核实节点和去前缀后的请求目标。清除校准数据后才计成功对照。

[整版写入](05-forwarding-error-evidence.txt#L202)从 06:00:18.881161 至 06:00:18.881951 UTC，精确切换点未知。用写入完成后读回时刻向前检查 5 分钟，用写入开始前时刻向后检查 60 秒，保守覆盖切换时点的不确定性。两条路径的配置都只替换 `transport.tls.ca.pem_files`，从含两条 CA 的 `V10.pem` 换为仅含 CA 2 的 `V11.pem`，其余设置和服务端材料不变。

| 次序与期望 | 实际结果 |
| --- | --- |
| [V10 两条成功对照](05-forwarding-error-evidence.txt#L197) | `orders` 到节点一、`catalog` 到节点二，各 200，各一次指定 SNI 的全新握手和一次业务到达 |
| [V11 先验节点二](05-forwarding-error-evidence.txt#L239) | `catalog` 仍到节点二，200，握手和业务各一次 |
| [V11 连续两次访问节点一](05-forwarding-error-evidence.txt#L241) | `orders` 两次 502，错误 ID 为 `j82xkq33t`、`qthvw8y46`，均匹配 `x509: certificate signed by unknown authority`。每次只向节点一发起一次握手，零业务到达，无改道 |
| [独立直连，交叉验证两版 CA 文件](05-forwarding-error-evidence.txt#L245) | 节点一叶证书指纹前 12 位 `8e50fa696185`，V10 成功、V11 未知签发机构。节点二 `fc8991a2d8c2` 两版均成功。每次核对相同叶证书，无 HTTP 请求 |
| [只保留 catalog 的切换前对照](05-forwarding-error-evidence.txt#L250) | `orders` 缺可比成功，变更归因未知。另一位置的成功既不能替代对照，也不能抵消本位置的两次错误 |

**交接范围。** 本票复现了[规格 §5.2](../spec.md#52-完整判例)的转发证据部分。未运行产品主控或 Agent，绑定代次、管理请求、操作、审计及恢复写入不适用。未验证完整 60 秒本机观察、跨机隔离、并发归因、其他平台和构建。[T51](../issues/51-backend-health.md) 验证健康检查与恢复，[T52](../issues/52-forwarding-attribution.md) 验证产品错误归因，[T99](../issues/99-caddy-compatibility.md) 汇总构建组合，[T100](../issues/100-shared-ca-rollback.md) 验收整版回滚。
