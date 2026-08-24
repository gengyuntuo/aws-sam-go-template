# API

当前服务提供以下接口：

| 方法         | 路径                                    | 说明                              |
|--------------|-----------------------------------------|-----------------------------------|
| `GET`        | `/api/v1/health`                        | 健康检查                          |
| `POST`       | `/api/v1/users`                         | 创建用户                          |
| `GET`        | `/api/v1/users`                         | 查询用户列表                      |
| `GET`        | `/api/v1/users/:id`                     | 查询用户                          |
| `PUT`        | `/api/v1/users/:id`                     | 更新用户                          |
| `DELETE`     | `/api/v1/users/:id`                     | 删除用户                          |
| `POST`       | `/api/v1/sms/platform-accounts`         | 创建短信平台账号                  |
| `GET`        | `/api/v1/sms/platform-accounts`         | 查询短信平台账号列表              |
| `GET`        | `/api/v1/sms/platform-accounts/:id`     | 查询短信平台账号                  |
| `PUT`        | `/api/v1/sms/platform-accounts/:id`     | 更新短信平台账号                  |
| `DELETE`     | `/api/v1/sms/platform-accounts/:id`     | 删除短信平台账号                  |
| `POST`       | `/api/v1/sms/template-configs`          | 创建短信模板配置                  |
| `GET`        | `/api/v1/sms/template-configs`          | 查询短信模板配置列表              |
| `GET`        | `/api/v1/sms/template-configs/:id`      | 查询短信模板配置                  |
| `PUT`        | `/api/v1/sms/template-configs/:id`      | 更新短信模板配置                  |
| `DELETE`     | `/api/v1/sms/template-configs/:id`      | 删除短信模板配置                  |
| `POST`       | `/api/v1/sms/messages/batch`            | 群发短信                          |
| `POST`       | `/api/v1/sms/messages/personalized`     | 点对点发送短信                    |
| `POST`       | `/api/v1/sms/verification-codes`        | 发送短信验证码                    |
| `POST`       | `/api/v1/sms/verification-codes/verify` | 验证短信验证码                    |
| `GET`/`POST` | `/api/v1/sms/callback`                  | 短信平台回调（按 `msgtype` 分发） |
| `GET`/`POST` | `/api/v1/sms/callback/uplink`           | 接收上行消息                      |
| `GET`/`POST` | `/api/v1/sms/callback/report`           | 接收状态报告                      |

Swagger 详细定义保存在 `docs/swagger.yaml`，可通过 `make swagger` 重新生成。

四个短信发送与验证码接口均使用 API Key + HMAC-SHA256 认证，签名格式参见
[项目架构中的认证说明](architecture.md)。

## 短信平台回调

短信平台以 query string（或表单）推送上行消息与状态报告，可共用 `/api/v1/sms/callback`
一个地址（按 `msgtype` 分发），也可分别配置 `/uplink` 与 `/report` 两个地址。

上行消息（`msgtype=0`）参数：

| 参数          | 说明                             |
|---------------|----------------------------------|
| `msgtype`     | 固定为 `0`                       |
| `phone`       | 手机号                           |
| `subid`       | 扩展号                           |
| `content`     | 上行短信内容                     |
| `receivetime` | 接收时间，格式 `yyyyMMddHHmmss`  |

状态报告（`msgtype=2`）参数：

| 参数          | 说明                                       |
|---------------|--------------------------------------------|
| `msgtype`     | 固定为 `2`                                 |
| `phone`       | 手机号                                     |
| `reqid`       | 发送批次 ID，与 `phone` 一起匹配下行消息   |
| `receivetime` | 状态报告接收时间，格式 `yyyyMMddHHmmss`    |
| `sendtime`    | 短信下发时间，格式 `yyyyMMddHHmmss`        |
| `state`       | 状态报告码，`0` 表示发送成功               |

提交返回码（`ReqCode`）与状态报告码（`State`）的完整对照表维护在
`internal/sms/provider/yuexin/codes.go`，可通过 `yuexin.ReqCodeMessage`、
`yuexin.StateMessage`、`yuexin.IsSubmitSuccess`、`yuexin.IsDelivered` 查询。
