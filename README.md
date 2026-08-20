# AWS SAM Gin

基于 Gin、GORM 和 MySQL 的 Go REST API，可在本地运行，也可通过 AWS SAM 部署至 Lambda。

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

`DATABASE_DSN` 为空时应用可以在无数据库模式下启动。配置 DSN 后，启动时会建立并检查 MySQL 连接。

```shell
curl http://localhost:8080/api/v1/health
```

Swagger UI：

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
| MySQL          | `127.0.0.1:3306`        |
| Redis          | `127.0.0.1:6379`        |
| MinIO          | `http://127.0.0.1:9000` |
| MinIO Console  | `http://127.0.0.1:9001` |
| DynamoDB Local | `http://127.0.0.1:8000` |

如果直接用 compose 启动应用：

```shell
docker compose up --build app
```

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
