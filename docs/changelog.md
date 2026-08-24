# 发行记录

本页记录短信平台各版本的功能变更、改进与修复。版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)（SemVer）规范。

## [未发布]

### 新增
- 将关系型数据库驱动与本地开发环境切换为 PostgreSQL。
- 短信发送请求通过 DynamoDB 记录状态并投递 SQS，由下行 Lambda 调用 provider 后回写结果。
- 完善项目文档：新增平台介绍、使用说明、项目架构与发行记录页面。
- SQS 重新设计：拆分为短信下行接口队列与短信上行接口队列，各自配置独立的死信队列。

## [0.1.0] - 2026-08-21

### 新增
- 短信平台初始版本。
- 基于 Gin + GORM + PostgreSQL 的 REST API 框架。
- 统一的 `Response[T]` 响应封装与 camelCase 字段规范。
- 基于 zap 的请求日志与恢复中间件（非发布模式 Console，发布模式 JSON）。
- 支持 `DATABASE_DSN` 为空时的 DB-less 运行模式。
- 独立的短信下行、短信上行与死信队列三个 Lambda 入口（`cmd/sms-downlink-handler`、`cmd/sms-uplink-handler`、`cmd/dlq-handler`），用于 SQS 短信任务处理。
- Swagger 文档生成（`make swagger`）与 MkDocs 文档站点。
- 本地 Docker Compose 开发环境与 AWS Lambda 部署支持。
