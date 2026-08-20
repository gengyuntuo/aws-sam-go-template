# AWS SAM Gin

基于 Gin、GORM 和 MySQL 的 Go REST API，可本地运行，也可部署到 AWS Lambda。

## 本地开发

```shell
cp .env.example .env
docker compose up -d
make run
```

## 文档

- API 源定义：`docs/swagger.yaml`
- Swagger 生成：`make swagger`
- MkDocs 配置：`mkdocs.yml`

