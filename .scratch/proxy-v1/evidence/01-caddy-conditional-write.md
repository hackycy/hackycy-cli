# T01 · Caddy 根配置条件写入验证

**本次通过。** macOS arm64 上的 [Caddy v2.11.9 官方标准构建](https://github.com/caddyserver/caddy/releases/tag/v2.11.9)接受匹配的整份配置，拒绝过期写入。新配置因监听端口冲突加载失败后，原管理端、完整配置和业务转发都通过复查。**构建仍是候选**。[T20](../issues/20-instance-preflight.md) 汇总准入，[T99](../issues/99-caddy-compatibility.md) 汇总构建组合。本次未验证重启恢复、TLS、持续无中断或其他平台及模块组合。

## 复现

在仓库根目录用 Go 1.27.5 运行[单机验收测试](../../../acceptance/caddy_conditional_write_test.go)。以下命令适用于 macOS arm64。复测其他构建时，直接把 `YCY_CADDY_BIN` 指向已核验的可执行文件绝对路径，另存该次记录。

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
  YCY_CADDY_BIN="$dir/caddy" CGO_ENABLED=0 go test -tags=acceptance -count=1 -v \
    -run '^TestCaddyConditionalRootWrite$' ./acceptance
)
```

未设置变量时常规验收会跳过此项。留证须看到 `--- PASS: TestCaddyConditionalRootWrite` 和完整观测，单看包退出码不够。每次重新分配目录和端口，ETag 也会变化。

测试只启动自己的 `caddy run --config current.json`，将工作目录、HOME、XDG 配置和数据目录隔离到该次临时目录，关闭配置持久化。管理请求只拨该目录下的 Unix 套接字，不接收已有实例地址，不使用环境代理或跟随重定向。独立 HTTP 客户端通过回环 TCP 新连接访问 Caddy，后端回显节点、方法和带阶段标识的请求路径。结束时回收子进程和实例目录。

## 实测记录

[完整输出](01-caddy-conditional-write.txt)保留了模块清单、起始文件、每份请求、读回及客户端结果，仅整理空白。2026-12-31 17:21:31 UTC，macOS 26.5.1，Darwin 25.5.0 arm64，Go 1.27.5。实验直接访问 Caddy，未涉及主控、绑定或管理审计。

- `caddy version` 返回 `v2.11.9 h1:bhZtcRKQOq0fuLvEgCdPYvUxXyGn9kzjG4lh2332DTE=`。标准模块 136 个，含 `http.handlers.reverse_proxy`。二进制 SHA-256 为 `151fe2febcc0e7baf8a88d2e206953b813975aca3b0e35dd5573d826972caecd`。
- PID 30167，管理端点 `/tmp/TestCaddyConditionalRootWrite1128311443/001/admin.sock`。业务入口 `127.0.0.1:60007`。V10、A、B 三个回环后端分别监听 60006、60012、60015。
- 两个客户端各自 `GET /config/`。每次写入都将读取的根 ETag 连同引号原样用作 `If-Match`，向 `POST /config/` 提交整份 `application/json`。读回解析后逐项比较整棵 JSON 树，忽略对象键序和空白，保留数组顺序。

| 操作 | 期望 | 实际 |
| --- | --- | --- |
| A、B 先读，探测旧服务 | 同一条件、同一份 V10 | 两次 200，均为 `"/config/ beaf89cc3f6eba9a"`。客户端收到 `200 V10 GET /probe?step=B-initial` |
| A 提交 A | 接受替换，移除 V10 服务器，转发到 A | POST 200，根读回只含预期的 A 服务器，新条件为 `"/config/ eaa8a0642ddbe4da"`。客户端收到 200 A |
| B 持最初条件提交 B | 412，A 未被覆盖 | POST 412，重读完整配置及条件仍为 A，客户端收到 200 A。停止 B 的写入 |
| 用冲突后新读的条件提交另一份配置，要求监听 V10 后端占用的 60006 | 在加载时明确拒绝，复查管理端、拒绝前的配置及转发 | POST 500，响应明确指出 60006 绑定失败。原套接字 GET 200，整份 A 与条件未变，客户端收到 `200 A GET /probe?step=after-rejection` |
| 第三个客户端按当时条件分别切到 V10、再改回 A | 核实两次切换，比较首尾条件 | 两次 POST 200，读回及转发依次为 V10、A。首尾 ETag 完全相同，漏看中间变化的 A 无法据此识别写入历史 |

## 判定边界

- **条件缺失或不适用**　缺根 ETag、多个值或作用域不符时停止写入。不能以子树条件、客户端计算的摘要、无条件请求或 `/load` 补救。遇到 412 要重新核对现场。即使条件匹配，也不能阻止后续外部写入。参见 [Caddy 并发配置变更](https://caddyserver.com/docs/api#concurrent-config-changes)。
- **响应中断**　写入结果未知。只复查同一实例，不重发、不自动回滚。多次读到旧版也不能排除迟到写入。须取得请求完成、未开始且许可失效或相关进程与请求均已终止的证据，再按[未决写入规则](../spec.md#415-状态协调与下发)核实。
- **管理端失联**　单列不可达，继续记业务探测结果。业务可用无法证明根配置未变。
- **证据不足**　仅有 500、读回不完整、缺少明确拒绝原因或未核实转发都不能算通过。读回或转发与预期不符则该项失败。其他构建若响应格式不同，需核查原始记录后再判定。

开发时另做客户端故障对照。读取时去掉 ETag，测试在首次 POST 前停止。收到 A 的响应后丢弃回执并返回 EOF，测试报告结果未知，复查仍见 A 且未继续写。拒绝后只将复查指向不存在的临时套接字，测试报告管理端失联，业务仍返回 200 A。三种对照均按预期使测试失败，未实测网络中断时的迟到写入或 Caddy 自身管理端迁移。
