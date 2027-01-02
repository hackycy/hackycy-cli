# ycy proxy server

在当前进程中启动主控。默认监听 `127.0.0.1:1206`，无需本机 Caddy。成功时标准输出显示实际绑定地址、管理台入口和 Agent 接入状态。按 Ctrl+C 退出，Unix 上也可发送 SIGTERM。主控只关闭自己的服务，不启动、接管或停止 Caddy。

```bash
ycy proxy server
ycy proxy server -a ::1 -p 0
ycy proxy server --state-dir ./server --instance-dir ./instances
```

打开启动输出中的 `Console` 地址即可访问内嵌管理台。运行时无需 Node.js。登录后可修改密码、查看本人会话及退出。总控列出获权环境及当前角色。总控管理员还可创建环境、管理用户并看到全局审计入口。环境管理员可在环境工作区维护本环境成员及三种环境角色。

## 首次启动与本机重置

首次启动请使用全新的私有状态目录。可提前放入下文的 `https/` 和 `agent/` 证书目录。主控创建总控管理员 `admin`，把随机初始密码写入状态目录下的 `initial-admin-password`。Unix 文件权限为 `0600`，Windows 使用专用 DACL。请像保管密码一样保护该文件，不要把它复制到日志或备份中。

标准输入、输出和错误流都接在交互终端上时，首次启动显示一次密码。后台、CI 或输出被重定向时，只提示相对状态目录的文件位置。重启不会再次显示密码。初始化中断后用相同目录重新启动。若打印时中断，请直接查看私有文件。

如果账号仍使用初始密码，但文件丢失或内容无法核实，启动会拒绝开放管理入口。总控管理员无法登录时，先停止主控，再用主控运行账号在本机交互终端执行以下命令。使用与启动时相同的状态目录。

```bash
ycy proxy server --state-dir ./server --reset-admin admin
```

若初始管理员已降级、禁用或删除，改用当前总控管理员的用户名。该操作仅重置已有且启用的总控账号。它取得同一把目录锁，记录全局审计，更新密码校验信息和凭据版本，在终端交付一次临时密码后退出。不会监听端口或重建初始密码文件。交付中断需再次显式重置。初始和临时密码均标记为首次使用须改密。重置同时撤销该用户的全部会话。

密码文件权限异常时，先核实归属、修复权限或安全移除该文件，再显式重置。重置提交后若中断，下次启动会续办旧文件清理。临时密码不会再次显示。

## 登录、改密与退出

在管理台输入用户名和密码。首次登录后，重新输入当前密码并确认新密码。新密码不能与当前密码相同或全为空白，按 UTF-8 编码最多 72 字节。改密立即撤销本人在浏览器和脚本中的所有会话，须用新密码重新登录。若初始密码文件未能清理，请核实文件归属及权限，修复后重启主控。旧密码已失效。

登录后可查看用户 ID、总控权限、时限及当前到期时间。空闲 2 小时或签发满 24 小时即到期，取先到者。页面只在真实交互时报告活动，刷新页面、切回标签页或查询身份不续期。可退出当前会话或本人全部会话。

### 独立脚本

使用[OpenAPI 3.1 契约](../../../../internal/proxyapi/openapi.yaml)中的 JSON 接口。以下路径均以 `/api/v1` 开头。脚本无需浏览器或 SSE，不携带浏览器 Cookie 和来源头，不在命令行、URL 或日志中写入密码或会话值。

| 请求 | 请求体与结果 |
| --- | --- |
| `POST /login` | 发送 `username` 和 `password`。仅在该次响应取得 `token`。后续请求用 `Authorization: Bearer <token>` |
| `POST /password` | 发送 `currentPassword` 和 `newPassword`。若登录返回 `password_change_required`，仅允许改密或退出。成功后重新登录。若 `cleanupPending` 为真，按上文核查文件 |
| `GET /me` | 返回 `user`，含用户名、稳定 ID、总控权限、空闲和累计秒数限制、签发与到期时间。可独立轮询 |
| `POST /activity` | 发送 `{}` 显式报告活动，返回更新后的 `user`。不能延长累计时限 |
| `POST /logout` | 发送 `{"scope":"current"}` 或 `{"scope":"all"}`，分别退出本次或本人全部会话 |

无效或过期会话返回 401，尚须改密时访问受保护资源返回 403。收到 503 时保留 `requestId` 并核对结果。若错误码为 `logout_pending`，当前访问已阻断，尚未确认持久撤销。运维人员应保留 `control/logout-<requestId>.json`，恢复审计写入后重启主控并核对补录结果。如果审计和本机记录都未能写入，重启可能使原会话重新生效。请先隔离管理入口，核实并撤销受影响的会话后再开放访问。

浏览器先向同源 `GET /session` 取得 HttpOnly、SameSite=Strict 的 Cookie 和 `csrfToken`。HTTPS 下 Cookie 带 Secure。登录和所有写请求同时校验 Origin 和 `X-CSRF-Token`。登录成功后使用替换后的 Cookie 与令牌。浏览器刷新或主控重启后可重新初始化。

## 环境与 Hosts 工作区

首次登录并改密后，总控管理员可选「本机接入」或「添加远端」。本机由主控直接管理，远端需要 Agent 主动连接主控。两种引导都只创建逻辑环境。环境可长期未绑定，创建和重启不会自动连接或接管 Caddy。当前已开放 Hosts 工作区导航、环境设置和环境成员管理，Host 配置、实例接入和完整审计查询由后续功能提供。

选择名称进入 Hosts。环境页头显示名称和当前位置，通过「返回总控」重新选择。每个标签页独立使用地址中的环境 ID。刷新或打开深链时，主控重新核对权限。环境不可见或已不存在时，请从「环境管理」选择获权环境。总控管理员可进入「环境设置」修改名称和描述。环境管理员可从侧栏进入「环境成员」，管理本环境显式成员。离开有输入的表单时，选择留在原页或放弃修改。浏览器刷新、关闭页面时由浏览器提示。

保存后如果未收到结果，请保留当前标签页。临时断线时表单会暂停编辑。恢复连接并重新核权后，选择「核对原请求」可按原内容和原请求键查证结果。关闭或刷新页面会丢失本页草稿和待核对的请求键。

### 脚本选择和维护环境

以下路径以 `/api/v1` 开头。脚本和浏览器受相同的访问限制。总控管理员自动拥有全部环境的管理权限。创建不会附加显式角色。

| 请求 | 请求体与结果 |
| --- | --- |
| `GET /environments` | 返回 `environments` 数组，只有当前可见的环境。每项有 `environmentId`、`name`、`description`、`role` 和 `bound`。角色为 `viewer`、`editor` 或 `administrator` |
| `POST /environments` | 总控管理员发送 `{"name":"华东","description":"测试集群","administrators":["lee"]}`。`administrators` 选填，为已有用户的准确用户名，创建时授予本环境管理员角色；创建者不另增加显式角色。返回 201 和稳定的环境 ID。名称去除首尾空白后不能为空或含控制字符，本机和远端忽略大小写统一查重；初始管理员不存在或重复返回 422 |
| `GET /environments/{envId}` | 返回 `environment` 及有效角色。只能使用 ID。环境不可见或不存在均返回 404 |
| `PUT /environments/{envId}` | 总控管理员发送 `name` 和 `description` 替换展示信息，不接受 `administrators`。省略描述会清空它，显式传入 `null` 返回 400 并保留原值。成功返回 200，ID 和授权保持不变。对可见环境无写权限时返回 403 |

每次写入带独立的 `Idempotency-Key`，格式见下文。成功回执含 `requestId`、`environmentId`、`changed`、`replayed` 和 `deduplicateUntil`。响应丢失或审计中断时，先恢复连接和审计，再用原键、原路径和原内容核对原结果。随后按 ID 查询最新状态。去重至少 24 小时，过期后仍应核实。名称或请求键冲突返回 409，修正被拒的内容后使用新键。

### 环境成员与角色

总控管理员自动管理全部现有和新建环境，这份权限不是显式角色，不会出现在成员列表。其他用户按环境获得一个显式角色：只读者 `viewer`、配置编辑者 `editor` 或环境管理员 `administrator`；同一用户在同一环境最多一个显式角色，未获授权的环境不可见。总控降级并重新登录后只保留显式角色。

环境管理员（或总控管理员）可在环境工作区打开「环境成员」，只列出本环境的显式成员。按已有用户的准确用户名授予、变更或撤销角色，不能授予或修改总控身份。成员变更立即生效，不撤销会话，也不影响其他环境；撤掉最后一位显式环境管理员仍会成功，响应与页面提示由总控管理员负责管理。删除账号同时撤销其显式角色，同名新用户取得新 ID，不继承原角色或历史。非管理员打开成员深链时，主控返回 403 且页面不显示成员；环境不可见或不存在时返回 404。

创建环境时可在「初始环境管理员（选填）」中每行填写一个已有用户的准确用户名，或通过请求的 `administrators` 数组指定。初始角色与环境创建及审计共同提交；用户名不存在或重复时整个创建被拒绝，不留下环境或部分角色。

成员写入与审计在同一事务提交：审计不可写时返回 `503`，角色不变。请求键与同一环境的名称更新共用去重范围；同一键改换动作、对象或内容返回 `409`。操作人、目标用户的当时用户名与稳定用户 ID、变更前后角色和结果写入本环境审计；无效用户名或角色等输入不回显、不落库。每个请求都重新核对当前角色和可见性，拒绝先于字段校验。

| 请求 | 请求体与结果 |
| --- | --- |
| `GET /environments/{envId}/members` | 环境管理员查询本环境显式成员，按用户名排序。返回 `environmentId` 和 `members`（`userId`、`username`、`role`）。未登录 401，可见但非环境管理员 403，不可见或不存在 404 |
| `PUT /environments/{envId}/members` | 环境管理员按准确用户名授予或变更角色。发送 `{"username":"lee","role":"editor"}`，`role` 为 `viewer`、`editor` 或 `administrator`。返回 200，`role` 为生效角色 |
| `DELETE /environments/{envId}/members` | 环境管理员撤销角色。发送 `{"username":"lee"}`，返回 200，`role` 为 `null` |

每次成员写入都带独立的 `Idempotency-Key`。成功回执含 `requestId`、`environmentId`、`userId`、`username`、`role`、`changed`、`replayed`、`deduplicateUntil`；撤销或降级最后一位显式环境管理员时另有 `notice: "last_environment_administrator"`。无变化返回 `changed: false`。重送沿用原请求结果与提示。角色不存在或用户名无效返回 422，并以 `details.field` 指向 `role`、`username` 或 `administrators`。

### 实时通知与轮询

浏览器管理台登录后订阅全局 `GET /api/v1/me/events`，进入获权环境时另行订阅该环境的 `GET /api/v1/environments/{envId}/events`（SSE，`text/event-stream`）。脚本可用短期 Bearer 会话订阅，也可完全不用 SSE：收到通知、重连或重新聚焦时按当前权限重查 `GET /me`、`GET /environments`、`GET /environments/{envId}` 和成员列表即可得到同一结果，不依赖事件重放。脚本轮询同样的查询接口也能独立核对权限与状态。

| 事件类型 | 含义 | 可披露标识 |
| --- | --- | --- |
| `session` | 当前会话已失效或被撤销（仅全局流） | 无 |
| `environment` | 可见环境、名称或角色变化 | `environmentId`（失去可见性时省略） |
| `members` | 环境成员或成员账号权限变化 | `environmentId`、`relatedId`（目标用户稳定 ID） |

每个事件以 `id`、`event`、`data` 三行发送并以空行结束；`data` 与 [OpenAPI 3.1](../../../../internal/proxyapi/openapi.yaml) 的 `Event` 一致，仅含事件 ID、类型和准许披露的环境及关联 ID，不含用户名、环境名称、请求体或会话值。`members` 事件仅发给本环境管理员和总控管理员，其他角色通过全局流获知自身角色变化。首版不重放丢失的通知。三种环境角色均可订阅本环境事件；环境不可见返回 404，尚未改密返回 403，无有效会话返回 401，均保持 JSON 问题响应。

订阅、轮询、心跳和自动重连都不更新会话活动时间，不延长空闲 2 小时或累计 24 小时期限。会话过期、退出、改密、强制下线或账号禁用时主控向全局流发送 `session` 事件并结束全部订阅（环境流直接结束）；失去环境访问权时结束该环境的订阅并丢弃尚未送达的排队通知，其他环境不受影响。服务关闭时释放全部订阅。

浏览器页面收到通知、重连或重新聚焦后重新核对权限与状态；断线时暂停编辑，恢复后重新查询。降为只读时立即移除编辑、确认和超出权限的数据；完全失权时停止该环境订阅并清除页面数据。按旧权限发出或切换环境前的迟到响应不会回填当前页面。SSE 只通知变化，不代替查询和写入时的逐次核权。订阅属于普通浏览，不逐次记审计；无会话、不可见环境、来源不符和权限不足的拒绝与普通 API 一样分别记入全局或该环境审计。需要留痕的变更与审计在同一事务提交，审计失败时不发出事件。

## 用户管理

总控管理员从总控进入「用户管理」，也可直接打开 `/users`。新建的是普通账号。用户名精确匹配，限 1 至 64 个字符，不含控制字符或首尾空白。创建或重置后请立即安全交付临时密码，确认保存后关闭提示。首次登录须改密。如果丢失响应，请先核对原请求，再按需要发起新的重置。

账号列表显示稳定用户 ID、用户名、总控身份、启停及改密状态。重置、禁用、删除、授予或撤销总控权限都会撤销目标用户的全部会话。强制下线只适用于其他用户，允许用户重新登录。本人退出请用会话页的退出按钮或脚本接口。启用不会恢复旧会话。删除永久撤销授权，同名新用户取得新 ID，历史保留原 ID。

移交最后一个总控账号前，请先授予另一位用户总控权限，核实其已启用并完成改密。主控在提交时检查，若禁用、删除、降级或在线重置会令总控无人可用，返回 `409 last_administrator`。全部管理员无法登录时，请使用本机重置流程。

### 脚本管理账号

以下接口均要求已改密的总控会话，路径仍以 `/api/v1` 开头。每次写操作发送独立的 `Idempotency-Key` 请求头，键为 1 至 200 个可见 ASCII 字符，不含逗号，建议用随机 UUID。浏览器的 DELETE 也需同源和防跨站校验。

| 请求 | 请求体与结果 |
| --- | --- |
| `GET /users` | 查询 `users`。从中取得目标的 `userId`。普通用户返回 403 |
| `POST /users` | 发送 `{"username":"lee"}`，成功返回 201 |
| `POST /users/{userId}/{action}` | 发送 `{}`。操作为 `reset-password`、`disable`、`enable`、`grant-administrator`、`revoke-administrator` 或 `force-logout`，成功返回 200 |
| `DELETE /users/{userId}` | 无请求体，成功返回 200 |

成功时返回 `requestId`、`userId`、`changed`、`replayed` 和 `deduplicateUntil`。仅创建或重置的首次成功响应含 `temporaryPassword`。结果不明时使用相同身份、原键和原参数核对。管理台可点击「核对原请求」。重送必须仍有权限，重用键更改操作、对象或内容返回 409。去重至少 24 小时，到期不代表之前的操作未执行。核对当前状态请重新读取账号列表。

如禁用、撤销总控权限或强制下线返回 `503 restriction_pending`，当前访问已阻断，永久撤权尚未确认。保留 `control/restriction-<requestId>.json`，恢复审计写入并重启主控，再核对账号状态和补录凭据。审计和独立记录均无法写入时，请先隔离管理入口，重启后核查并落实撤权再重新开放。

## 受限恢复

主控在状态目录中核对 `identity.json`、独立的 `emergency.json` 以及 `control/` 中的数据库 `server.db`、主密钥 `master.key`、初始化记录 `initialization.json` 和运行记录 `run.json`。CLI 的 Fork 和 CM 配置与密钥另行保管。请分开保管主控数据库和配套主密钥，勿将整个目录当作备份。

主控仅续办证据一致的初始化。记录缺失、互相矛盾或无法核实阻断状态时，进程以非零状态退出，并尽可能把最近一次原因写入 `restricted-recovery.json`。请保留现场，核对同一主控的配套记录。不要删除标记、手工建库或用空目录代替原目录。所有本机记录同时丢失或回退时，仅靠本机无法判断此前是否初始化过。

### 本机核验

停机后，主机运维人员可用 SQLite 只读打开 `control/server.db`，从 `startup_audit` 视图核对本机启动、交付和重置记录。以 `generation` 区分恢复代次，`subject` 标识对应主控、账号或运行。只读核对时请勿导出数据库或密码文件。

```sql
SELECT recorded_at, generation, action, subject, reason, outcome, id, related
FROM startup_audit ORDER BY recorded_at;
```

`deliver_initial` 表示已登记首次交付，`reset_admin` 的 `committed` 表示换密已提交。对应的 `presentation` 通过 `related` 关联原记录 ID。`written` 只说明终端写入成功，后台写入的内容仅为文件位置。若为 `unconfirmed` 或没有对应记录，无法确认输出结果。初始密码仍可查私有文件，临时密码遗失须再次显式重置。

从 `session_audit` 核对用户会话。登录、改密、退出和拒绝记录的 `id` 为响应中的 `requestId`。`revoke_session` 的 `related` 指向原登录 ID。若退出曾中断，`startup_audit` 中的 `recover_logout` 通过 `related` 关联退出请求。普通查询和正常活动不逐次记审计。

```sql
SELECT recorded_at, generation, source, action, subject, reason, outcome, id, related
FROM session_audit ORDER BY recorded_at;
```

从 `user_audit` 核对有请求键的账号变更。操作人和目标分别按 `actor_id` 和 `subject` 识别。重送的 `related` 指向原请求，`last_administrator` 说明拒绝原因。`force_logout` 与本人 `logout` 分别留痕。紧急阻断恢复后的 `recover_restriction` 在 `startup_audit` 中关联原请求。创建和重置的 `presentation` 通过 `related` 指向原请求。`written` 只表示主控写出了响应，不能证明客户端已经收到密码。缺少记录或结果为 `unconfirmed` 时按交付不明处理。各环境的授权影响在 `environment_audit` 中按 `environment_id` 独立记录，`related` 指向全局请求。

```sql
SELECT recorded_at, generation, source, actor_id, actor_name, action, subject, subject_name,
       reason, outcome, id, related
FROM user_audit ORDER BY recorded_at;
```

核对环境创建时，用回执中的 `requestId` 查找 `global_audit.id`。成功记录的 `subject` 为环境 ID，环境内对应记录的 `related` 指向该全局请求；初始管理员的 `set_environment_role` 记录同样以 `related` 指向该创建请求，`reason` 为 `initial_administrator`。修改名称或描述时，直接按 `requestId` 核对 `environment_audit.id`。成员授予、变更、撤销和重送分别记录为 `set_environment_role`、`revoke_environment_role` 和 `replay_member_request`；`subject` 与 `subject_name` 是目标的稳定用户 ID 和当时用户名，`before_role` 与 `after_role` 保留前后角色，`changed_fields` 仅在提交变更时为 `role`。拒绝记录 `reason` 为安全错误码，不写入无效用户名或角色原文；环境可见但权限不足的拒绝记入该环境，不可见环境与不存在的目标只记全局审计。`changed_fields` 只列出变更的字段名称，拒绝或无变化时为空。

```sql
SELECT recorded_at, generation, environment_id, source, action, actor_id, actor_name,
       subject, subject_name, before_role, after_role, changed_fields, reason,
       outcome, id, related
FROM environment_audit
WHERE action IN ('create_environment', 'update_environment', 'replay_environment_request',
                 'set_environment_role', 'revoke_environment_role', 'replay_member_request')
ORDER BY recorded_at;
```

## 页面与开发模式

管理台只在以下路径响应 GET 和 HEAD。刷新深链会保留地址，页面加载本身不授予访问权限。

- 总控入口 `/`、`/environments`、`/users`、`/audit`
- 环境 Hosts 列表 `/environments/{envId}/hosts`、详情 `/environments/{envId}/hosts/{hostId}` 和成员 `/environments/{envId}/members`。ID 使用字母、数字、下划线和连字符

先运行 `./build/ycy proxy server`，再运行 `pnpm --dir web dev:proxy`，打开 Vite 输出的地址。默认开发端口为 5175，后端为 `http://127.0.0.1:1206`。使用其他回环端口时设置 `YCY_WEB_BACKEND`。

开发与生产共用[页面路径规则](../../../../web/proxy/pages.txt)。用户 API 和 SSE 走同源 `/api/v1`，开发服务器保留浏览器的 Host、Origin、Cookie 与 CSRF 头。浏览器写请求须同源并带 `X-CSRF-Token`。页面使用 `no-store`，生产构建中的版本化资源可长期缓存。

## 参数

| 参数 | 行为 |
| --- | --- |
| `-a, --address` | 管理入口的 IP 地址。`localhost` 固定为 `127.0.0.1`。回环使用 HTTP，非回环强制 HTTPS |
| `-p, --port` | 默认 1206，范围 0 到 65535，0 由系统选择空闲端口 |
| `--state-dir` | 主控状态目录，默认在平台状态目录下的 `ycy/proxy/server`。运行期间独占其中的 `.writer.lock`，请保留该文件 |
| `--reset-admin <用户名>` | 在本机重置指定总控账号并退出，要求交互终端及独占状态目录 |
| `--instance-dir` | 本机实例目录，默认在平台状态目录下的 `ycy/proxy/instances`，独立于主控状态目录 |
| `--caddy-admin` | 默认 `http://127.0.0.1:2019`。仅接受带端口的 HTTP(S) 回环 IP 地址或下述 Unix Socket。启动时不连接管理端 |
| `--agent-listen` | 默认关闭。显式指定 `IP:端口` 后另开独立 mTLS 入口，例如 `127.0.0.1:8443`。IPv6 需加方括号。该入口不提供管理台 |

平台状态目录沿用 fs 的约定。Linux 优先使用 `XDG_STATE_HOME`，否则使用 `~/.local/state`。macOS 使用 `~/Library/Application Support`。Windows 优先使用 `LOCALAPPDATA`，否则使用用户目录下的 `AppData/Local`。

主控创建缺少的目录。Unix 上已有目录须归运行用户所有且权限为 `0700`。Unix Socket 写作 `unix:///绝对路径/admin.sock`，要求直接父目录归运行用户所有且权限为 `0700`。若 Caddy 尚未创建套接字，主控仍可启动。已有套接字须归运行用户所有且仅限本人访问。不接受普通文件或套接字符号链接。Windows 请使用回环地址。

## 证书装载

下列路径相对于 `--state-dir`。运维人员在启动前放置 PEM 文件，更换后重启主控。私钥使用未加密 PEM，Unix 上须归运行用户所有且仅本人可读写，建议权限为 `0600`。Windows 的状态目录、实例目录和私钥文件要求受保护的专用 DACL，仅授权当前用户、SYSTEM 和 Administrators。

| 入口 | 文件与信任 |
| --- | --- |
| 非回环管理入口 | `https/cert.pem` 和 `https/key.pem`。证书链从叶证书开始。默认按系统根验证，私有链须附上自签根，也可使用自签叶证书。访问端需另行信任对应证书 |
| Agent | `agent/cert.pem` 和 `agent/key.pem`，另用 `agent/ca.pem` 提供一张独立自签 CA 证书。服务端和客户端证书均须由该 CA 信任。缺少有效客户端证书时无法访问 |

使用具体 IP 时，证书的主题备用名称（SAN）须包含该 IP。监听 `0.0.0.0` 或 `::` 时，使用证书中首个具体 DNS 名或可用 IP 作为访问地址。请保证该地址能指向主控。缺少所需材料、密钥不匹配、证书过期、用途或名称不符、绑定失败均以非零状态退出。

## 相关命令

- [ycy proxy](../README.md)
