# XinChao 部署文档

## 快速开始

```bash
# 1. 克隆项目
git clone <repo-url> xinchao
cd xinchao

# 2. 一键部署
bash scripts/deploy.sh
```

部署脚本会自动检查环境、创建 `.env`、构建镜像、启动服务、等待健康检查。

部署完成后访问: **http://localhost**

---

## 环境要求

| 软件 | 最低版本 | 说明 |
|------|----------|------|
| Docker | 20.10+ | 容器运行时 |
| Docker Compose | 2.0+ | 多容器编排 |
| 内存 | 4GB+ | 推荐 8GB |
| 磁盘 | 10GB+ | 镜像 + 数据 |
| 端口 | 80, 3000, 5432, 6379, 8000, 8080 | 确保未被占用 |

---

## 配置说明

复制 `.env.example` 为 `.env` 并填写：

```bash
cp .env.example .env
```

### 必填项

| 变量 | 说明 | 示例 |
|------|------|------|
| `JWT_SECRET` | JWT 签名密钥 | `openssl rand -hex 32` |
| `OPENAI_API_KEY` | LLM API Key | `sk-xxx` |

### 可选项

| 变量 | 说明 | 何时需要 |
|------|------|----------|
| `OPENAI_BASE_URL` | LLM API 地址 | 使用非 OpenAI 服务时 |
| `OPENAI_MODEL` | 模型名称 | 默认 `gpt-4o-mini` |
| `SMTP_*` | 邮件服务配置 | 需要邮箱验证码登录时 |
| `STRIPE_*` | Stripe 支付配置 | 需要会员支付功能时 |
| `GOOGLE_CLIENT_ID` | Google OAuth | 需要 Google 登录时 |
| `DATABASE_*` | 数据库配置 | 默认值即可满足 |
| `REDIS_*` | Redis 配置 | 默认值即可满足 |

### 环境变量完整列表

```bash
# 数据库（Docker 内部通信，一般不需要改）
DATABASE_HOST=postgres
DATABASE_PORT=5432
DATABASE_USER=xinchao
DATABASE_PASSWORD=xinchao123
DATABASE_DBNAME=xinchao

# Redis（Docker 内部通信，一般不需要改）
REDIS_HOST=redis
REDIS_PASSWORD=

# JWT（必须修改！）
JWT_SECRET=<random-secret>

# AI 服务（必须配置）
OPENAI_API_KEY=sk-xxx
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_MODEL=gpt-4o-mini

# 邮件（可选）
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM=your@gmail.com

# Stripe（可选）
STRIPE_SECRET_KEY=sk_test_xxx
STRIPE_WEBHOOK_SECRET=whsec_xxx
STRIPE_PRO_PRICE_ID=price_xxx

# Google（可选）
GOOGLE_CLIENT_ID=xxx.apps.googleusercontent.com
```

---

## 手动部署

如果不使用部署脚本，可以手动操作：

```bash
# 1. 创建 .env
cp .env.example .env
vim .env

# 2. 构建镜像
docker compose build

# 3. 启动服务
docker compose up -d

# 4. 查看状态
docker compose ps

# 5. 查看日志
docker compose logs -f
```

---

## 服务架构

```
Internet → :80 (nginx)
              ├── / --------→ web:3000 (Vue SPA)
              ├── /api/ ----→ server-go:8080 (Go API)
              └── /ws/ ----→ server-go:8080 (Socket.IO)

server-go:8080
              ├── postgres:5432 (pgvector)
              ├── redis:6379
              └── ai-service:8000 (Python AI)
```

### 端口映射

| 服务 | 内部端口 | 外部端口 | 说明 |
|------|----------|----------|------|
| nginx | 80 | 80 | 反向代理入口 |
| web | 3000 | 3000 | 前端（可选直连） |
| server-go | 8080 | 8080 | API（可选直连） |
| ai-service | 8000 | 8000 | AI 服务（可选直连） |
| postgres | 5432 | 5432 | 数据库 |
| redis | 6379 | 6379 | 缓存 |

---

## 数据备份与恢复

### 备份

```bash
# 备份数据库（默认保留 7 天）
bash scripts/backup.sh

# 备份并保留 30 天
bash scripts/backup.sh 30
```

备份文件保存在 `backups/` 目录。

### 恢复

```bash
# 查看可用备份
bash scripts/restore.sh

# 恢复指定备份
bash scripts/restore.sh backups/xinchao_20260101_120000.sql
```

---

## 健康检查

```bash
bash scripts/health-check.sh
```

检查项目：
- Docker 容器运行状态
- 端口连通性
- HTTP 健康端点
- 数据库连接
- 存储卷状态

---

## 常见问题

### 1. 端口被占用

```bash
# 查看占用端口的进程
lsof -i :80
lsof -i :5432

# 修改 docker-compose.yml 中的端口映射
ports:
  - "8080:80"  # 改为其他端口
```

### 2. 数据库连接失败

```bash
# 检查 postgres 是否就绪
docker compose exec postgres pg_isready

# 查看 postgres 日志
docker compose logs postgres

# 重建数据库（会丢失数据！）
docker compose down -v
docker compose up -d
```

### 3. AI 服务报错

```bash
# 检查 API Key 配置
grep OPENAI_API_KEY .env

# 查看 AI 服务日志
docker compose logs ai-service

# 测试 AI 服务
curl http://localhost:8000/health
```

### 4. 前端白屏

```bash
# 检查 nginx 配置
docker compose exec nginx cat /etc/nginx/conf.d/default.conf

# 重建前端
docker compose build web
docker compose up -d web
```

### 5. 权限问题

```bash
# 修复脚本权限
chmod +x scripts/*.sh

# 修复数据目录权限
sudo chown -R 1000:1000 backups/
```

---

## 生产环境建议

### HTTPS

在 `nginx/nginx.conf` 前添加 SSL 配置，或使用 Cloudflare/Traefik 等反向代理：

```nginx
server {
    listen 443 ssl;
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    # ... 其余配置
}
```

### 域名

修改 `nginx/nginx.conf` 中的 `server_name`：

```nginx
server_name your-domain.com;
```

### 日志

```bash
# 实时查看所有日志
docker compose logs -f

# 查看特定服务日志
docker compose logs -f --tail=100 server-go

# 日志文件大小限制（在 docker-compose.yml 中添加）
logging:
  driver: "json-file"
  options:
    max-size: "10m"
    max-file: "3"
```

### 自动重启

所有服务已配置 `restart: unless-stopped`，服务器重启后会自动恢复。

### 数据持久化

- PostgreSQL 数据: `postgres-data` volume
- Redis 数据: `redis-data` volume
- 备份文件: `backups/` 目录

---

## 更新部署

```bash
# 拉取最新代码
git pull

# 重新构建并部署
docker compose build
docker compose up -d

# 如果有数据库迁移，需要重建 postgres
docker compose down postgres
docker compose up -d postgres
```

---

## 卸载

```bash
# 停止服务（保留数据）
docker compose down

# 停止服务并删除数据（不可恢复！）
docker compose down -v
rm -rf backups/
```
