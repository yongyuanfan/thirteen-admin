# 生产部署与运维

## 1. 必填环境变量

完整模板见 [.env.example](../.env.example)，已按「应用/HTTP、JWT、数据库、缓存、日志、功能开关」分类并带注释。生产配置 `config/settings.yml` / `config/settings.container.yml` 使用 `${VAR}` 占位符，启动时校验：

```bash
JWT_SECRET=$(openssl rand -hex 32)     # 至少 32 字节
MYSQL_HOST=...
MYSQL_PORT=3306
MYSQL_USER=...
MYSQL_PASSWORD=...                     # 不能为空或 123456
MYSQL_DATABASE=thirteen-admin
REDIS_HOST=...
REDIS_PORT=6379
REDIS_PASSWORD=...                   # 生产缓存必须是 Redis，且密码不能为空或 123456
CORS_ALLOWED_ORIGINS=https://admin.example.com
TRUSTED_PROXIES=10.0.0.0/8,172.16.0.0/12,192.168.0.0/16
```

`config/settings.yml` 中仍保留非敏感的主机/库名，可用上面的环境变量覆盖。任何密钥都不要提交到仓库。

## 2. 首次启动

- 数据库为空时，服务或 `migrate` 会执行初始化，并把随机 `admin` 密码写入权限为 `0600` 的文件，标准输出只打印路径：

```text
[bootstrap] initial admin password written to runtime/secrets/initial-admin-password.txt (change it on first login)
```

读取后应立即修改密码，并删除或限制该文件。不要把密码写进通用日志。

- 首次登录后必须修改密码；在修改前，除 `getInfo/getRouters/profile/updatePwd` 外的 API 会返回 `601`。
- 种子 SQL 为幂等语句；只要核心表非空就会拒绝自动种子，避免覆盖数据。
- 生产建议先备份数据库，再在预发验证初始化流程。

## 3. 迁移

`database.auto_migrate` 在生产配置中默认为 `false`。发版前显式迁移：

```bash
# 部署前显式迁移（可重复执行，种子只在空库执行）
/app/thirteen-admin-server migrate -c /app/config/settings.yml

# 迁移完成后直接启动服务。不要在生产配置里重新打开 auto_migrate。
```

发版前请备份数据库，在预发确认 DDL；大表变更使用 gh-ost/pt-osc。后续版本建议接入 golang-migrate/atlas，逐步替换 AutoMigrate。

## 4. 容器

```bash
JWT_SECRET=... MYSQL_PASSWORD=... docker compose up -d
```

- 健康检查：`GET /healthz` 同时检查数据库和缓存。
- 后端端口不要发布到公网。`docker-compose.yml` 只 `expose` 8080，由网关容器访问。
- 网关终止 TLS，并把 `X-Forwarded-Proto` 传给后端。`TRUSTED_PROXIES` 只填写网关所在网段，否则转发头会被忽略，refresh cookie 不会带 `Secure`。
- 上传目录 `profile/`、日志 `runtime/logs/`、一次性密码文件 `runtime/secrets/` 需要受控卷。`/profile` 必须登录后才能读取。

## 5. 安全基线

- 不要把 8080 直接暴露公网；只暴露网关。
- 会话：access token 只在前端内存，refresh token 通过 `HttpOnly; Secure; SameSite=Strict` Cookie 下发；网关需保留 `Cookie` 与 `X-Forwarded-Proto` 头。
- 定期轮换 `JWT_SECRET` 后所有会话失效，需评估窗口。
- 上传限制 10MB，仅允许 jpg/jpeg/png/gif/webp/pdf/docx/xlsx/pptx/zip/txt/csv，服务端校验文件头。
- 代码生成默认关闭；仅在开发环境通过 `features.code_gen_enabled: true` 开启。
- 定时任务只允许受控目标：`heartbeat`、`cleanOperLog`、`cleanLogininfor`、`cleanJobLog`。
- 登录连续失败 5 次锁定 15 分钟，可通过登录日志页解锁。

## 6. PostgreSQL 说明

当前种子 SQL 与代码生成使用 MySQL 方言；`database.driver=postgres` 仅适用于已由外部完成建表/初始化的环境，代码生成相关功能请勿使用。若需要完整的 PostgreSQL 支持，需要单独提供 `docs/thirteen-admin-postgres.sql` 并调整代码生成查询。
