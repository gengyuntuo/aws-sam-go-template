# API

当前服务提供以下接口：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/api/v1/health` | 健康检查 |
| `POST` | `/api/v1/users` | 创建用户 |
| `GET` | `/api/v1/users` | 查询用户列表 |
| `GET` | `/api/v1/users/:id` | 查询用户 |
| `PUT` | `/api/v1/users/:id` | 更新用户 |
| `DELETE` | `/api/v1/users/:id` | 删除用户 |

Swagger 详细定义保存在 `docs/swagger.yaml`，可通过 `make swagger` 重新生成。

