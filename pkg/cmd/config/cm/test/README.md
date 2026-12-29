# ycy config cm test

向选定的 CM 配置档发送一次测试请求，验证地址、模型和 API key 是否可用。

## 用法

```bash
ycy config cm test
ycy config cm test work
YCY_CM_API_KEY=sk-xxx ycy config cm test work
```

- 可选参数 `[profile]` 指定配置档；优先级为参数 > `YCY_CM_PROFILE` > 默认配置档 > 第一个已存储的配置档。
- 请求发往 `<baseURL>/chat/completions`，因此 base URL 需要包含 `/v1` 之类的版本前缀。
- 环境变量 `YCY_CM_BASE_URL`、`YCY_CM_MODEL`、`YCY_CM_API_KEY` 会覆盖存储值；提供 `YCY_CM_API_KEY` 时不需要解密存储的密钥。`YCY_CM_TEMPERATURE`、`YCY_CM_TIMEOUT_MS`、`YCY_CM_MAX_OUTPUT_TOKENS` 可覆盖数字参数。

运行 `ycy config cm test --help` 查看全局参数。

## 行为与限制

- 成功时显示提供方返回的响应内容和 `Done`。
- 缺少可用的 base URL、模型或 API key 时报 `No usable CM profile found. Run "ycy config cm add" or set YCY_CM_BASE_URL, YCY_CM_MODEL, and YCY_CM_API_KEY.`；指定的配置档不存在但环境变量齐全时也会按环境变量执行。
- HTTP 非 2xx、空响应、超时或连接失败都会报错并以退出码 1 结束；错误信息中的 API key 会被替换为 `[REDACTED]`。
- 只读操作，不修改配置，可在非交互环境运行。

## 相关命令

- [ycy config cm](../README.md)
- [ycy config cm set](../set/README.md)
- [配置与备份](../../../../../internal/appconfig/README.md)
- [根 README 命令索引](../../../../../README.md#命令)
