# T03 · 精确域名、通配符与 SNI 选证验证

**Caddy v2.11.9 默认选证不满足重叠域名的待签发隔离。** 已有 ECDSA 通配证书时，即使自动精确名将用 RSA，默认策略也会先出示通配证书。两者都用 ECDSA 时，按 ECDSA 筛选仍会借证。两次入口都信任了错误的证书，并且请求到达了精确后端。仅看入口信任、后端或加载回执都会漏掉问题。

在本次只有一张已有 ECDSA 通配证书、一个自动 RSA 精确名的实例中，按精确 SNI 限定 RSA 通过了待签发、签发、停用及续期验证。这个条件不能标识证书归属。**重叠自动 HTTPS 仍不作通用兼容声明，不开放未通过或未验证的组合。**

## 复现

在 macOS arm64 仓库根目录运行[验收测试](../../../acceptance/caddy_certificate_selection_test.go)。需要 Go、Unix 套接字及空闲回环端口。下面按 [T01](01-caddy-conditional-write.md) 核验官方发行包，另在临时目录安装 [Pebble](https://github.com/letsencrypt/pebble/tree/v2.10.3) 的两个命令。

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
  export CGO_ENABLED=0 TMPDIR=/tmp GOBIN="$dir"
  for tool in pebble pebble-challtestsrv; do
    go install "github.com/letsencrypt/pebble/v2/cmd/$tool@v2.10.3"
  done
  YCY_CADDY_BIN="$dir/caddy" YCY_PEBBLE_BIN="$dir/pebble" \
    go test -tags=acceptance -count=1 -v -run '^TestCaddyCertificateSelection$' ./acceptance
)
```

- [完整记录](03-caddy-certificate-selection.txt)只清理了行尾空白。2027-01-01 05:15:02 UTC 起，macOS 26.5.1、Darwin 25.5.0 arm64、Go 1.27.5。Caddy 发行包 SHA-512 校验通过，二进制 SHA-256 为 `151fe2febcc0e7baf8a88d2e206953b813975aca3b0e35dd5573d826972caecd`，版本 `v2.11.9 h1:bhZtcRKQOq0fuLvEgCdPYvUxXyGn9kzjG4lh2332DTE=`，136 个标准模块。Pebble 和 pebble-challtestsrv 均为 v2.10.3。
- 可将两个变量指向自备二进制绝对路径，DNS 工具须与 Pebble 同目录。缺 Caddy 跳过整组，缺 Pebble 跳过三个自动签发分支。复测核对构建、全部[六个分支](03-caddy-certificate-selection.txt#L410)与逐项观测。`borrows-wildcard` 两项的 PASS 表示复现了标为 `UNSUPPORTED` 的失败。新构建若行为变化，应重判并另留记录。
- 每个分支使用独立临时目录、HOME、XDG 目录、回环监听、Unix 管理套接字和两个记录请求的后端。以 `caddy run --config current.json` 加载已有通配证书及仅 HTTP 精确名。变更携根 ETag 整版写入并核对完整读回。测试显式配置路由和证书自动管理，关闭隐式 HTTPS 配置及配置自动保存。
- 实验域为 `selection.test`。DNS 工具仅供 Pebble 解析到 127.0.0.1。Caddy 的 ACME 主、测试地址均指向本次 Pebble，只用 HTTP-01。禁用授权复用、随机等待及随机拒绝有效 nonce，保持真实验证。回环转发器按挑战路径暂停同一轮请求，记录摘要，放行时保留名称和路径、改用 Caddy 的 HTTP 端口。Pebble 签发 30 秒证书，Caddy 每秒检查，续期窗口比例 0.75。
- **本机选证**直拨实例并指定 SNI。**入口信任**由同机另一客户端按域名发起连接，拨号固定到该回环监听，信任本次已有自签叶证书和 Pebble 根，核对名称、有效期、链及叶证书。两端都新建连接，不恢复 TLS 会话。放行挑战后每 100 毫秒重新握手，首次签发的正向分支不允许出现通配证书，续期只允许旧精确证书过渡到新精确证书。自动证书另按序列号向 Pebble 核对 Valid 和证书原文。下文指纹为叶证书 DER 的 SHA-256 前 12 位。
- **业务**发送 `GET /Docs/a%2Fb?x=2&x=1`，不跟随跳转。检查响应、Location 和两个后端的请求增量。转发时还核对节点、方法及原始请求目标。下表名称均省略 `.selection.test`，计数顺序为精确、通配。除明确写出的 308 外，所有收到的 HTTP 响应均无 Location。握手失败时没有 HTTP 响应，无法验证入口信任。

## 精确名与通配符

| 组合与期望 | 本机 SNI 与入口实测 | 业务实测及判定 |
| --- | --- | --- |
| [仅 HTTP 的 plain](03-caddy-certificate-selection.txt#L142) 只允许明文业务，精确 SNI 用 `drop` | plain 两次 TLS 握手均收到对端 internal error。未占用的 other 两次均为通配证书 7a9206a68784，入口信任 | plain HTTP 200（1,0），HTTPS（0,0）。other HTTPS 200（0,1）。通过 |
| [默认选证，自动 RSA](03-caddy-certificate-selection.txt#L217) 待签发不得借证 | app 待签发时两端均为通配证书 5e277204fd97，入口信任。签发后换为精确证书 abf57cc28c56，入口信任 | 等待时 HTTP 308（0,0），HTTPS 已经 200（1,0）。签发后 HTTPS 200（1,0）。**待签发隔离失败** |
| [精确 SNI 筛选 ECDSA，自动 P-256](03-caddy-certificate-selection.txt#L263) 期望同上 | app 待签发时两端均为通配证书 1a9f02630f64，入口信任。签发后换为精确证书 6d42a18d7379，入口信任 | 等待时 HTTP 308（0,0），HTTPS 已经 200（1,0）。签发后 HTTPS 200（1,0）。**待签发隔离失败** |

### 精确 SNI 筛选 RSA，自动 RSA-2048

[同一实例](03-caddy-certificate-selection.txt#L278) PID 17472，HTTP 62428、HTTPS 62429。已有证书只有 ECDSA 的 `*.selection.test`。加精确项后保留 `certificates.automate`，为 app 单独设置 `certificate_selection.public_key_algorithm=rsa`。other 始终作为未占用的代表名。

| 时点与期望 | 本机 SNI 与入口实测 | 业务实测及判定 |
| --- | --- | --- |
| [新增前](03-caddy-certificate-selection.txt#L281) 验证原覆盖 | app 两端均为通配证书 66be938aad15，入口信任 | HTTPS 200（0,1） |
| [暂停首次验证](03-caddy-certificate-selection.txt#L313) 不借证、不降级 | app 两次 TLS 握手均收到对端 internal error。other 两端仍为 66be938aad15，入口信任 | app HTTPS（0,0），HTTP 由精确规则返回 308 到 `https://app.selection.test:62429/Docs/a%2Fb?x=2&x=1`（0,0）。other HTTPS 200（0,1）。通过 |
| [放行并签发](03-caddy-certificate-selection.txt#L323) 选自己的证书 | Pebble 和两端均为 87eb4eefcd29，仅含 app 精确 SAN，入口信任，到期 05:15:33 UTC | HTTPS 200（1,0），HTTP 保持相同 308（0,0）。通过 |
| [关闭强制跳转](03-caddy-certificate-selection.txt#L350) 双协议转发 | app 两端仍为 87eb4eefcd29，other 两端仍为 66be938aad15，入口均信任 | app HTTP 和 HTTPS 各 200（1,0），other HTTPS 200（0,1）。通过 |
| [停用后保留自动管理](03-caddy-certificate-selection.txt#L381) 验证和续期继续，禁止新业务 | 05:15:05.182 读回停用。05:15:12.514 收到另一挑战，暂停时两端仍为旧精确证书。放行后 05:15:13.047 核实新证书 1043dcdedac4，到期推至 05:15:41。两端一致，入口信任 | 精确名在停用后、挑战暂停时和续期后 HTTP、HTTPS 均为 404。整段两后端计数不变。随后 other 仍选原通配证书，入口信任，HTTPS 200（0,1）。通过 |

## 协议和端口

首条规则用 `vars` 比较声明端口和实际监听端口，用 `vars_regexp` 检查原始绝对形式请求目标是否声明了相反协议。HTTPS 另启用 `strict_sni_host`。预期冲突时不转发、不跳转，下列冲突实测均为（0,0）。

| 操作 | 实测结果 |
| --- | --- |
| [端口对照](03-caddy-certificate-selection.txt#L155) 正常请求 other，再在 Host 声明 `:8443` | HTTP 62313 正常返回 308 至 `https://other.selection.test:62314/Docs/a%2Fb?x=2&x=1`。冲突时 plain 的 HTTP 转发、other 的 HTTP 跳转及 HTTPS 转发均改为 421。HTTPS 仍在本机和入口出示 be774ba68d88，入口信任 |
| [SNI 与 Host 不同](03-caddy-certificate-selection.txt#L168) 用 other 握手，声明 plain | 两端选 be774ba68d88，入口信任 other，HTTP 421 |
| [错投监听](03-caddy-certificate-selection.txt#L173) 明文到 62327，TLS 到 62326 | 前者 400，无 TLS。后者本机收到非 TLS 记录，域名客户端报告 HTTPS 请求收到明文 HTTP 响应，没有可验证证书或成功的 HTTPS 响应 |
| [绝对形式](03-caddy-certificate-selection.txt#L181) 明文声明 https，TLS 声明 http，端口均正确 | 均为 421。明文无 TLS，TLS 两端均选 5eafa663e7ee，入口信任 |

## 交接范围

本机普通用户无法绑定回环 80 和 443。这里只验证显式高端口、HTTP/1.1 及指定输入。未验证默认端口省略、域名规范化、其他客户端或网络、公网域名资格与签发、TLS-ALPN-01、同实例其他 RSA 证书、异构多实例、管理面准入、预览及查环。没有在用户实例试写，也没有涉及产品绑定、恢复代次或审计。

[T71](../issues/71-redirect-responses.md) 仍需验证真实服务端口和规范跳转，[T72](../issues/72-wildcard-handoff.md) 负责待签发查环与通配接手，[T99](../issues/99-caddy-compatibility.md) 按实际构建和完整组合判定准入。依据[规格 4.12](../spec.md#412-https-证书与后端信任-ca)，不能可靠隔离的组合须在保存前拒绝。
