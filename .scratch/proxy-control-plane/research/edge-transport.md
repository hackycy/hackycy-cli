# Portainer 单环境的访问边界与 Edge 管理通道

范围限定为 [Docker Standalone 的 Edge Agent Standard](https://docs.portainer.io/admin/environments/add/docker/edge)。下文实现细节固定在 Portainer Server 社区版与 Agent 的 `2.39.0`。**最近报到、隧道可用、某次操作成功是三件事。** [心跳计算](https://github.com/portainer/portainer/blob/2.39.0/api/internal/endpointutils/endpointutils.go#L213-L229)与[隧道探测](https://github.com/portainer/portainer/blob/2.39.0/api/chisel/tunnel.go#L120-L155)均不检查操作结果。

## 谁能进入环境

- [首页](https://docs.portainer.io/user/home)列出环境卡片，点击卡片进入对应环境。服务端按用户及团队权限[过滤列表](https://github.com/portainer/portainer/blob/2.39.0/api/http/handler/endpoints/endpoint_list.go#L96-L116)，对指定环境的操作另做[访问检查](https://github.com/portainer/portainer/blob/2.39.0/api/http/security/bouncer.go#L149-L178)。进入环境后，具体资源还受[资源权限](https://docs.portainer.io/advanced/access-control)约束。
- 社区版支持[基础授权及环境组继承](https://docs.portainer.io/admin/environments/groups)。商业版（BE）的[角色](https://docs.portainer.io/admin/user/roles)允许同一用户在不同环境取得不同权限，全局管理员可以管理全部环境。这些规则说明管理入口的授权范围，不能据此推断底层网络、配置存储或回滚已隔离。

## 谁发起连接

[标准模式](https://docs.portainer.io/admin/environments/add/docker/edge)的两个默认 TCP 端口都在 **Server**。Agent 主动访问 `9443`（HTTPS API，与 UI 共用）和 `8000`（按需反向隧道）。远端无需向 Server 开放 Agent 入站管理端口。[异步模式](https://docs.portainer.io/admin/environments/add/docker/edge-async)只需 API 入口，[快照](https://docs.portainer.io/user/home/snapshot)只反映采集时刻。

| 阶段 | 双方职责与可观察结果 |
| --- | --- |
| 登记 | Server 为环境生成 `EDGE_ID`（UUID）和 `EDGE_KEY`。后者把 API 地址、隧道地址、隧道服务端指纹和环境 ID 编成 Base64。[登记材料](https://docs.portainer.io/advanced/edge-agent#creating-an-edge-agent-in-portainer) |
| 轮询与绑定 | Agent 默认每 5 秒[按环境 ID 请求状态并携带 Edge ID](https://github.com/portainer/agent/blob/2.39.0/edge/client/portainer_edge_client.go#L163-L183)。若尚无绑定，Server 可在[首次报到时关联](https://github.com/portainer/portainer/blob/2.39.0/api/http/handler/endpointedge/endpointedge_status_inspect.go#L126-L171)。已有 ID 不匹配会被[拒绝](https://github.com/portainer/portainer/blob/2.39.0/api/http/security/bouncer.go#L180-L214)。[设置](https://docs.portainer.io/admin/settings/edge)还可要求 ID 已预先登记。 |
| 请求管理 | [交互访问](https://docs.portainer.io/advanced/edge-agent#when-portainer-forces-the-edge-agent-to-establish-a-tunnel)或[首次采集快照](https://github.com/portainer/portainer/blob/2.39.0/api/http/handler/endpointedge/endpointedge_status_inspect.go#L151-L171)会触发 Server 按环境标记 `REQUIRED`，分配[限定转发端口的会话凭据](https://github.com/portainer/portainer/blob/2.39.0/api/chisel/tunnel.go#L33-L82)。Agent 从轮询响应取得这些信息，[向 Server 建隧道](https://github.com/portainer/agent/blob/2.39.0/edge/poll.go#L287-L340)。Server 通过分配的本地端口反向访问 Agent。 |
| 闲置关闭 | Server [闲置阈值为 4 分 30 秒](https://github.com/portainer/portainer/blob/2.39.0/api/chisel/service.go#L20-L23)，超时检查时[尝试取快照并清理会话](https://github.com/portainer/portainer/blob/2.39.0/api/chisel/service.go#L255-L295)。Agent 收到 `IDLE` 或自身超时（[默认 5 分钟](https://github.com/portainer/agent/blob/2.39.0/README.md#L156-L164)）关隧道，仍继续轮询。 |
| 意外断开 | [轮询失败后 Agent 加随机延迟重试](https://github.com/portainer/agent/blob/2.39.0/edge/poll.go#L146-L181)。运行中的[隧道客户端](https://github.com/portainer/agent/blob/2.39.0/go.mod#L24)会[退避重连](https://github.com/jpillora/chisel/blob/v1.10.0/client/client_connect.go#L20-L65)。闲置关闭后由下次 `REQUIRED` 再触发建连。 |

[环境列表中的心跳](https://github.com/portainer/portainer/blob/2.39.0/api/internal/endpointutils/endpointutils.go#L213-L229)仅检查距上次报到是否在两倍轮询间隔加 20 秒以内。默认间隔 5 秒时窗口为 30 秒。`IDLE` 可以有正常心跳，`REQUIRED` 只表示需要通道。[Server 还要探测转发端口](https://github.com/portainer/portainer/blob/2.39.0/api/chisel/tunnel.go#L108-L155)，探测成功也不能证明 Caddy 已加载目标版本或站点转发正常。

## 哪一层验证什么

- **轮询和隧道分开核对。** [官方 mTLS 指南](https://docs.portainer.io/advanced/mtls)将其列为 BE 可选功能。双方信任 CA，各有证书和私钥，Agent 仍携带 Edge ID 和 Edge Key。[轮询客户端](https://github.com/portainer/agent/blob/2.39.0/edge/client/build.go#L127-L179)可按配置校验服务端、提供客户端证书。
- **隧道另有认证。** [产品文档](https://docs.portainer.io/advanced/edge-agent)将 8000 描述为 TLS 隧道。[Agent 2.39.0](https://github.com/portainer/agent/blob/2.39.0/chisel/client.go#L62-L90)向 Chisel 传入服务端指纹和会话凭据，只在 FIPS 模式下显式配置 HTTPS、CA、证书与私钥。底层有 [SSH 握手](https://github.com/jpillora/chisel/blob/v1.10.0/client/client_connect.go#L93-L111)，受保护的 Agent 请求另有[签名校验](https://github.com/portainer/agent/blob/2.39.0/README.md#L181-L199)。据此无法断言所有版本、部署模式或两条连接都强制 mTLS。
- **本项目已确认的边界**见本地工作区的《ycy proxy 多环境代理控制面首版决策地图》。远端 Agent 主动出站并必须使用 mTLS，一个环境只对应一个独立 Caddy 管理端点。Portainer 的 CA 校验说明无法证明客户端证书与某个环境一一绑定。环境接管与换机、证书绑定、轮换与吊销仍待讨论。
