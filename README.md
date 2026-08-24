# AWS SAM Gin

基于 Gin、GORM 和 PostgreSQL 的 Go REST API，可在本地运行，也可通过 AWS SAM 部署至 Lambda。

## 目录结构

```text
.
├── cmd/server/          # 应用入口
├── internal/
│   ├── app/             # 应用组装与生命周期
│   ├── config/          # 环境变量配置
│   ├── database/        # GORM 与连接池
│   ├── dto/             # HTTP 请求与响应对象
│   ├── handler/         # HTTP Handler
│   ├── model/           # GORM 数据模型
│   ├── repository/      # 数据访问层
│   ├── router/          # Gin 路由
│   └── service/         # 业务逻辑层
├── .env.example
├── docker-compose.yml
├── Makefile
└── template.yaml
```

## 本地运行

```shell
cp .env.example .env
set -a && . ./.env && set +a
make run
```

也可以直接在项目根目录放置 `.env` 文件，程序启动时会自动读取。
`GIN_MODE=debug` 时日志输出为 Console，`GIN_MODE=release` 时输出为 JSON。

`DATABASE_DSN` 为空时应用可以在无数据库模式下启动。配置 DSN 后，启动时会建立并检查 PostgreSQL 连接。
短信发送接口还需要 Redis、DynamoDB 与 SQS；本地 Compose 会创建 `sms_requests` 表及短信上下行队列。

```shell
curl http://localhost:8080/api/v1/health
```

Swagger UI（默认关闭，设置 `ENABLE_SWAGGER_UI=true` 后开启）：

```text
http://localhost:8080/swagger/index.html
```

## 本地依赖栈

```shell
docker compose up -d
```

会启动以下组件：

| 服务           | 地址                    |
|----------------|-------------------------|
| PostgreSQL     | `127.0.0.1:5432`        |
| Redis          | `127.0.0.1:6379`        |
| MinIO          | `http://127.0.0.1:9000` |
| MinIO Console  | `http://127.0.0.1:9001` |
| DynamoDB Local | `http://127.0.0.1:8000` |

如果直接用 compose 启动应用：

```shell
docker compose up --build app
```

`app` 服务会通过 `.env` 读取环境变量，并优先使用 `DATABASE_DSN_DOCKER`、`REDIS_ADDR_DOCKER`、
`DYNAMODB_ENDPOINT_DOCKER`、`SQS_ENDPOINT_DOCKER` 与 `SMS_DOWNLINK_QUEUE_URL_DOCKER` 连接 Compose 内部服务。

除根接口和 health 接口外，所有 API 都使用统一响应结构 `{code,msg,data}`。
实现方式参考: [response.go](internal/dto/response.go) swag 对泛型支持不佳，为了方便文档展示，
可以使用 `type UserResponseDoc = Response[UserResponse]` 来定义类型。
API 返回字段统一使用 camelCase，例如 `createdAt`、`updatedAt`。

## 测试与构建

```shell
make test
make build
mkdocs build
```

## AWS SAM 部署

```shell
sam build
sam deploy --guided
```

GitHub Pages 需要在仓库设置里选择 `Deploy from a branch`，并指向 `gh-pages` 分支。
