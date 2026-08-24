# 项目架构

短信平台采用清晰的分层架构，核心业务与数据流为 **handler → service → repository → model**，通过构造函数注入完成依赖装配，避免使用全局变量。

## 分层与模块职责

| 模块                       | 职责                                                                                       |
|----------------------------|--------------------------------------------------------------------------------------------|
| `cmd/server/main.go`       | HTTP 应用入口（`GinFunction`）：加载配置、设置 Gin 模式、构建 zap 日志器并启动 HTTP 应用。 |
| `cmd/sms-downlink-handler` | Lambda 入口（`SmsDownlinkHandlerFunction`）：消费短信下行接口队列。                        |
| `cmd/sms-uplink-handler`   | Lambda 入口（`SmsUplinkHandlerFunction`）：消费短信上行接口队列。                          |
| `cmd/dlq-handler`          | Lambda 入口（`DlqHandlerFunction`）：消费两条 SQS 死信队列并归档。                         |
| `internal/lambda/sqs`      | 通用 SQS 消息处理器，供各 Lambda 入口复用（支持批量部分失败）。                            |
| `internal/config`          | 加载环境变量，自动读取 `.env`（`godotenv`）。                                              |
| `internal/app`             | 打开数据库、执行迁移、装配路由并处理优雅关闭。                                             |
| `internal/router`          | 创建 Gin 引擎，安装请求日志与恢复中间件，暴露 `/`、可选的 `/swagger/*any` 与 `/api/v1`。   |
| `internal/handler`         | HTTP 处理器，承载 Swagger 注解，负责请求解析与错误映射。                                   |
| `internal/service`         | 业务逻辑层。                                                                               |
| `internal/repository`      | 数据访问层，DB-less 模式下返回 `ErrDatabaseUnavailable`。                                  |
| `internal/model`           | 数据模型定义。                                                                             |
| `internal/database`        | 基于 GORM/PostgreSQL，支持 `DATABASE_DSN` 为空时的 DB-less 模式。                          |
| `internal/dto`             | 统一响应封装 `Response[T]` 及文档专用别名。                                                |
| `internal/logging`         | 集中式 zap 配置：非发布模式 Console，发布模式 JSON。                                       |

## 请求处理流程

1. 客户端向 `/api/v1` 提交短信相关请求。
2. `internal/router` 的中间件完成请求日志记录与异常恢复。
3. `handler` 解析请求并调用 `service`。
4. `service` 执行业务逻辑，通过 `repository` 访问数据。
5. `repository` 借助 GORM 操作 PostgreSQL；无数据库时返回 `ErrDatabaseUnavailable`。
6. 结果以统一的 `Response[T]` 封装返回（根路径与健康检查端点除外）。

## 异步短信处理

平台通过 AWS SQS 对短信任务进行解耦，划分为两条业务队列，且每条队列都配置独立的死信队列（DLQ）：

| 队列             | 逻辑资源           | 队列名                      | 死信队列                               | 说明                              |
|------------------|--------------------|-----------------------------|----------------------------------------|-----------------------------------|
| 短信下行接口队列 | `SmsDownlinkQueue` | `${StackName}-sms-downlink` | `SmsDownlinkDlq` (`-sms-downlink-dlq`) | 平台向运营商/终端下发短信（MT）。 |
| 短信上行接口队列 | `SmsUplinkQueue`   | `${StackName}-sms-uplink`   | `SmsUplinkDlq` (`-sms-uplink-dlq`)     | 终端向平台上报短信（MO）。        |

- 每条业务队列均设置 `RedrivePolicy`（`maxReceiveCount: 3`），消费失败超过阈值的消息自动转入对应的死信队列。
- 死信队列的消息保留期为 14 天（`MessageRetentionPeriod: 1209600`）。
- 消费函数：`SmsDownlinkHandlerFunction`（入口 `cmd/sms-downlink-handler`）与 `SmsUplinkHandlerFunction`（入口
  `cmd/sms-uplink-handler`），启用 `ReportBatchItemFailures` 实现批量部分失败重试。
- 死信归档：`DlqHandlerFunction` 同时消费两条死信队列，经 Kinesis Firehose 将消息归档至 S3（`DlqArchiveBucket`）。

### 短信下行处理流程

1. 短信发送接口使用 UUIDv4 的 16 字节原始值生成 Base62 `reqId`。
2. Service 根据 API Key 和 `templateId` 查询有效的短信平台账号及模板配置。
3. 原始发送请求以 `queued` 状态写入 DynamoDB `SmsRequestsTable`，分区键为 `reqId`。
4. 不包含 provider 密码的下行消息发送到 `SmsDownlinkQueue`；入队失败时记录状态为 `enqueue_failed`。
5. `SmsDownlinkHandlerFunction` 消费消息，根据账号 ID 从 PostgreSQL 加载 provider 凭据，并调用阅信 provider。
6. 调用成功后记录 `submitted` 以及 provider 返回的请求 ID、响应码和响应消息；失败时记录 `failed`、错误码和错误信息。
7. provider 业务拒绝属于终态，不重试；网络、HTTP 解码等瞬时错误由 SQS 重试，超过阈值后进入 DLQ。

DynamoDB 状态包括：`queued`、`enqueue_failed`、`processing`、`submitted`、`failed`。

## 关键约定

- 通过构造函数装配 service、repository、handler 与中间件依赖，避免全局变量。
- API 响应统一使用 `internal/dto/response.go` 中的 `Response[T]` 封装；根路径与健康检查端点为唯一例外。
- API 载荷的 JSON 字段名使用 camelCase。
- Swagger 注解位于 handler 中，修改后通过 `make swagger` 重新生成。
- 使用既有的 zap 辅助函数与中间件，避免新增额外的日志路径。

## 部署形态

- **本地**：Docker Compose + `make run`。
- **AWS Lambda**：通过 AWS SAM 打包部署，`make build-GinFunction` 构建 Lambda bootstrap。
- `docs/` 保存生成的 Swagger 输出，`mkdocs.yml` 驱动 GitHub Pages 文档站点。

## 烽火平台接口安全认证

### 短信功能接口认证

基于 API Key + HMAC-SHA256 签名机制。

API key生成算法:

API Key = "ak_" + Substr(Base62(user_id + timestamp + salt), 0, 24)

Secret Key生成算法：

Secret Key = "sk_" + Base62(CSPRNG(32))

客户端发送请求时必须提供 `X-Api-Key`、`X-Timestamp`、`X-Nonce` 和 `X-Signature`。签名原文按以下格式拼接：

```text
UPPERCASE_HTTP_METHOD + "\n" +
REQUEST_PATH + "\n" +
X_TIMESTAMP + "\n" +
X_NONCE + "\n" +
LOWERCASE_HEX(SHA256(RAW_REQUEST_BODY))
```

使用 Secret Key 对上述 UTF-8 字符串计算 HMAC-SHA256，结果以小写十六进制写入 `X-Signature`。

- `X-Timestamp` 为 UNIX 秒级时间戳，与服务端时间偏差不得超过 5 分钟。
- `X-Nonce` 长度不得超过 32，同一 API Key 在有效时间窗口内不得重复使用相同 nonce。
- 服务端使用 Redis `SET key value NX EX seconds` 原子占用 nonce，实现跨实例防重放。
- API Key 不存在、账号未启用、签名错误、请求过期或 nonce 重复时统一返回 `401 unauthorized`。

### 管理功能接口认证

基于 JWT Token。

## 烽火平台验证码登录功能
