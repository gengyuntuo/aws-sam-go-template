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

启动时会自动迁移 `users` 表。用户接口如下：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/api/v1/users` | 创建用户 |
| `GET` | `/api/v1/users` | 查询用户列表 |
| `GET` | `/api/v1/users/:id` | 查询用户 |
| `PUT` | `/api/v1/users/:id` | 更新用户 |
| `DELETE` | `/api/v1/users/:id` | 删除用户 |

创建或更新请求：

```json
{
  "name": "Alice",
  "email": "alice@example.com"
}
```

## 测试与构建

```shell
make test
make build
```

## AWS SAM 部署

```shell
sam build
sam deploy --guided
```
