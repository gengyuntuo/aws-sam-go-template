# 项目开发说明

本页介绍短信平台的环境准备、本地运行、测试与接口调用方式。

## 环境要求

- Go：版本以 `go.mod` 中的 `go 1.25.0` 为准。
- Docker / Docker Compose：用于启动本地依赖（PostgreSQL 等）。
- Make：用于执行常用构建与测试命令。

## 配置

平台通过环境变量进行配置，`internal/config` 会自动读取项目根目录下的 `.env` 文件（基于 `godotenv`）。

```shell
cp .env.example .env
```

关键环境变量：

- `DATABASE_DSN`：数据库连接串。为空时平台以 **DB-less 模式** 运行，仓储层方法会返回 `ErrDatabaseUnavailable`。
- Compose 内部 PostgreSQL 地址可通过 `DATABASE_DSN_DOCKER` 覆盖，默认使用 `postgres:5432`。
- 本地 PostgreSQL 示例：`postgres://app:app_password@127.0.0.1:5432/app?sslmode=disable`。
- `REDIS_ADDR`：Redis 地址；短信接口使用 Redis 原子存储 nonce 以阻止请求重放。为空时应用仍可启动，但短信发送接口认证返回 503。
- Compose 内部 Redis 地址可通过 `REDIS_ADDR_DOCKER` 覆盖，默认使用 `redis:6379`。
- `DYNAMODB_ENDPOINT`、`SMS_REQUESTS_TABLE`：短信请求状态存储配置，本地默认表名为 `sms_requests`。
- `SQS_ENDPOINT`、`SMS_DOWNLINK_QUEUE_URL`：短信下行队列配置。
- `SMS_PROVIDER_BASE_URL`：`sms-downlink-handler` 调用阅信 provider 的基础 URL。
- `GIN_MODE`：Gin 运行模式（`debug` / `release` 等），影响日志格式。
- 本地 compose 服务使用 `.env` 与 `*_DOCKER` 变量作为容器内地址。

加载 `.env` 到当前 shell：

```shell
set -a && . ./.env && set +a
```

## 本地运行

```shell
docker compose up -d
make run
```

服务启动后，主要访问入口：

- `/`：根路径（健康信息，不使用统一响应封装）。
- `/api/v1`：业务接口前缀。
- `/swagger/*any`：可选的 Swagger UI（按配置开启）。

## 短信接口调用

所有 `/api/v1` 接口均返回统一的 `Response[T]` 封装，字段为 camelCase。示例：

```shell
curl -X POST http://localhost:8080/api/v1/... \
  -H "Content-Type: application/json" \
  -d '{ "...": "..." }'
```

错误码映射约定：

| 场景                                     | HTTP 状态码 |
|------------------------------------------|-------------|
| 记录不存在（`gorm.ErrRecordNotFound`）   | 404         |
| 唯一键冲突（duplicated key）             | 409         |
| 数据库不可用（`ErrDatabaseUnavailable`） | 503         |
| 其它未预期错误                           | 500         |

## 测试

```shell
# 全部测试
make test          # 等价于 go test ./...

# 单个包
go test ./internal/router -v

# 单个测试用例
go test ./internal/router -run '^TestSwaggerDocument$' -v
```

## 构建与生成

```shell
make build              # 构建二进制
make swagger            # 生成 Swagger 文档
make build-GinFunction  # 构建 Lambda bootstrap
```

## Git 钩子

```shell
make install-hooks
make hooks
```

- pre-commit：执行 `gofmt -s -w .` 与 `go vet ./...`。
- pre-push：执行 `go test ./...`。

## 参考文档

1. [阅信开发中心](https://www.jinloushiji.cn/help)
2. [短信平台模版接口协议](https://www.jinloushiji.cn/%E9%98%85%E4%BF%A1%E7%9F%AD%E4%BF%A1%E5%B9%B3%E5%8F%B0HTTP%E6%8E%A5%E5%8F%A3%E5%8D%8F%E8%AE%AE_%E6%A8%A1%E7%89%88%E6%8E%A5%E5%8F%A3v8.0.1.pdf)
