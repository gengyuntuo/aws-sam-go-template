# 数据库设计

本页描述短信平台的数据库设计，包括存储选型、通用约定、现有表结构以及规划中的短信相关表。

## 存储选型

- **数据库**：PostgreSQL。
- **ORM**：GORM（`gorm.io/driver/postgres`）。
- **迁移**：通过 `internal/database` 的 `Migrate` 使用 GORM `AutoMigrate` 自动建表/补列（见
  `internal/database/postgres.go`）。
- **DB-less 模式**：当 `DATABASE_DSN` 为空时不建立连接，仓储层方法返回 `ErrDatabaseUnavailable`。

## 通用约定

- **命名**：Go 结构体使用驼峰，GORM 默认将其映射为下划线蛇形的表名/列名（如结构体 `User` → 表 `users`，字段 `CreatedAt` → 列
  `created_at`）。API 载荷 JSON 字段为 camelCase，与数据库列名解耦。
- **主键**：模型使用 `uint64` + `primaryKey`，由 PostgreSQL 映射为自增 `BIGSERIAL` 主键。
- **时间戳**：统一包含 `created_at`、`updated_at`，由 GORM 自动维护。
- **软删除**：包含 `deleted_at`（`gorm.DeletedAt`）并建索引；删除为逻辑删除，查询默认过滤已删除记录。
- **字符编码**：PostgreSQL 数据库使用 UTF-8 编码。
- **错误映射**（handler 层统一约定）：`gorm.ErrRecordNotFound` → 404，唯一键冲突 → 409，`ErrDatabaseUnavailable` → 503，其它 →
  500。

## 现有表

### users（用户表）

对应 `internal/model/user.go` 中的 `User`。

| 列           | 类型           | 约束                   | 说明                    |
|--------------|----------------|------------------------|-------------------------|
| `id`         | `BIGSERIAL`    | PK                     | 主键                    |
| `wwid`       | `VARCHAR(6)`   | NOT NULL, UNIQUE       | WWID                    |
| `name`       | `VARCHAR(100)` | NOT NULL               | 用户名                  |
| `email`      | `VARCHAR(255)` | NOT NULL, UNIQUE       | 邮箱，唯一索引          |
| `is_active`  | `BOOLEAN`      | NOT NULL, DEFAULT TRUE | 是否激活                |
| `created_at` | `TIMESTAMPTZ`  |                        | 创建时间，GORM 自动维护 |
| `updated_at` | `TIMESTAMPTZ`  |                        | 更新时间，GORM 自动维护 |

索引：

- 主键：`id`
- 唯一索引：`wwid`,`email`

### sms_platform_account（短信平台账号表）

| 列             | 类型           | 约束                   | 说明                              |
|----------------|----------------|------------------------|-----------------------------------|
| `id`           | `BIGSERIAL`    | PK                     | 主键                              |
| `application`  | `VARCHAR(128)` | UNIQUE                 | 应用名称                          |
| `account`      | `VARCHAR(128)` | UNIQUE                 | 账号                              |
| `password`     | `VARCHAR(128)` | NOT NULL               | 密码                              |
| `is_active`    | `BOOLEAN`      | NOT NULL, DEFAULT TRUE | 是否激活                          |
| `ip_whitelist` | `VARCHAR(128)` | NOT NULL               | IP 白名单, 多个IP使用英文逗号分隔 |
| `api_key`      | `VARCHAR(128)` | UNIQUE                 | 应用 Key                          |
| `secret_key`   | `VARCHAR(128)` | NOT NULL               | 应用 Secret                       |
| `created_at`   | `TIMESTAMPTZ`  | NOT NULL               | 创建时间，GORM 自动维护           |
| `updated_at`   | `TIMESTAMPTZ`  | NOT NULL               | 更新时间，GORM 自动维护           |

索引：

- 主键：`id`
- 唯一索引：`application`,`account`, `api_key`

### sms_template_config （短信模板配置表）

| 列                 | 类型            | 约束                                                                               | 说明                                                         |
|--------------------|-----------------|------------------------------------------------------------------------------------|--------------------------------------------------------------|
| `id`               | `BIGSERIAL`     | PK                                                                                 | 主键                                                         |
| `platform_account` | `BIGINT`        | NOT NULL, FOREIGN KEY (`platform_account`) REFERENCES `sms_platform_account`(`id`) | 短信平台账户 ID                                              |
| `sign_id`          | `VARCHAR(128)`  | NOT NULL                                                                           | 短信平台端签名 ID，example: 8c9a109fffcb4af58bbea3edbb5c63b5 |
| `sign_name`        | `VARCHAR(128)`  | NOT NULL                                                                           | 短信平台端签名，example: 公司签名                            |
| `platform_id`      | `VARCHAR(128)`  | NOT NULL                                                                           | 短信平台端模板 ID，example: 293fd3aa96f411f18c4d0c42a1e809fa |
| `name`             | `VARCHAR(128)`  | NOT NULL                                                                           | 短信平台端模板名称， example: ptTestNew-PT2-AlertMergeTask   |
| `type`             | `VARCHAR(32)`   | NOT NULL                                                                           | 模板类型，example: 通知                                      |
| `content`          | `VARCHAR(1024)` | NOT NULL                                                                           | 模板内容                                                     |
| `is_active`        | `BOOLEAN`       | NOT NULL, DEFAULT TRUE                                                             | 是否激活                                                     |
| `created_at`       | `TIMESTAMPTZ`   | NOT NULL                                                                           | 创建时间，GORM 自动维护                                      |
| `updated_at`       | `TIMESTAMPTZ`   | NOT NULL                                                                           | 更新时间，GORM 自动维护                                      |

约束: `unique (platform_account, platform_id)`: 每个短信平台的账户下模板 ID 必须唯一

## 规划中的短信相关表

> 以下为结合平台「短信下行 / 短信上行」架构的 **设计建议**，尚未在代码中实现，供后续迭代参考。
> 落地时通过新增 `internal/model` 并在 `Migrate` 中注册即可。

## DynamoDB 短信请求记录

短信下行请求保存在 `SmsRequestsTable`，分区键为字符串 `reqId`。记录包含：

- 原始请求：账号 ID、发送类型、签名 ID、模板 ID、变量、手机号及创建时间。
- 处理状态：`queued`、`enqueue_failed`、`processing`、`submitted`、`failed`。
- Provider 结果：provider 请求 ID、响应码、响应消息、处理错误及最后更新时间。

发送请求先写入 DynamoDB，再投递 SQS，以保证 API 返回的 `reqId` 可以用于追踪完整处理状态。

## 迁移与变更

- 新增/修改模型后，在 `internal/database/postgres.go` 的 `Migrate` 中注册对应模型（`AutoMigrate(&model.Xxx{})`）。
- `AutoMigrate` 只做增量的建表/加列/加索引， **不会删除列或修改列类型**；破坏性变更需通过独立的迁移脚本人工处理。
- 索引与唯一约束应在模型 tag 中声明，保证迁移可复现。
