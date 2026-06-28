# XinChao MVP 全量补齐设计

> 目标：补齐 MVP 规格中所有 P0/P1 未完成功能，达到上线验收标准。

---

## 实施方案：分层递进

按依赖关系分 4 批：

1. **基础设施层** — SMTP 验证码 + Docker 部署
2. **核心体验层** — WebSocket 流式（Socket.IO）
3. **智能层** — 长期记忆 + 自动收藏错误句
4. **收尾** — 全链路测试 + CLAUDE.md 更新

---

## Part 1：邮箱验证码登录

### 现状

`LoginOrCreateByEmail` 直接用邮箱登录，无验证码。

### 后端改动

**新增 `POST /api/auth/verify`** — 发送验证码

- 请求：`{ "email": "user@example.com" }`
- 生成 6 位随机码，存 Redis key `verify:{email}`，TTL 5 分钟
- 限流：同一邮箱 60 秒内只能发一次，Redis key `verify_limit:{email}`
- 通过 SMTP 发送邮件，内容包含验证码和有效期提示
- 返回：`{ "code": 0, "message": "验证码已发送" }`

**改造 `POST /api/auth/login`** — 验证码校验

- 请求从 `{ email }` 改为 `{ email, code }`
- 从 Redis 取验证码比对，不区分大小写
- 匹配后删除验证码，执行原有 LoginOrCreate 逻辑
- 返回 JWT token（逻辑不变）

**配置新增** — `configs/config.yaml`

```yaml
smtp:
  host: ""
  port: 587
  username: ""
  password: ""
  from: ""
```

新增 `internal/config/config.go` 的 SMTP 配置结构体，`Load` 方法解析。

### 前端改动

**Login.vue 改造**

- 邮箱输入框 + 验证码输入框 + "发送验证码"按钮
- 点击发送后 60 秒倒计时禁用按钮，显示剩余秒数
- 输入验证码后点击"登录/注册"
- Google 登录流程不变

### 不做

验证码图片、手机号验证、多因素认证。

---

## Part 2：WebSocket 流式输出（Socket.IO）

### 现状

前端 `POST /api/chat/send` 同步等待，AI 回复一次性返回。

### AI 服务改动

**改造 `app/services/openai.py`**

- 新增 `chat_stream` 方法，`openai.ChatCompletion.create(stream=True)`
- 返回 async generator，逐 token yield
- 保留原 `chat` 方法兼容旧接口

**改造 `app/api/chat.py`**

- 新增 `POST /api/chat/stream` 端点
- 接收相同 ChatRequest（新增 `learning_profile` 可选字段）
- 返回 `StreamingResponse`（SSE 格式）
- chunk 格式：
  - `{"type": "token", "content": "..."}` — 逐 token
  - `{"type": "done", "full_response": {...}}` — 完整 JSON
  - `{"type": "error", "message": "..."}` — 错误

### 后端改动

**新增 `server-go/internal/ws/` 包**

- 使用 `github.com/zishang520/socket.io` 库（Socket.IO v4）
- 连接时校验 JWT token（query 参数 `token`）
- 监听 `chat:message` 事件，接收 `{ conversation_id, message }`
- 收到后 HTTP 调用 Python `/api/chat/stream`，逐行读取 SSE
- 每读到 chunk，向前端 emit：
  - `chat:token` — 逐字内容
  - `chat:done` — 完整 JSON（含结构化 AIMessageOutput）
  - `chat:error` — 错误信息
- 复用 chat.Service 的权限检查、消息存储、统计记录逻辑

**`cmd/server/main.go`**

- 注册 Socket.IO 服务，路径 `/ws/chat`
- 在 Gin 路由旁挂载 Socket.IO handler

**保留 `POST /api/chat/send`** — 作为非流式降级接口

### 前端改动

**安装 `socket.io-client`**

**改造 `useChat.ts`**

- 连接时携带 JWT token（query 参数）
- `sendMessage` 通过 socket emit `chat:message`
- 监听 `chat:token`，逐字追加到当前 AI 消息
- 监听 `chat:done`，解析完整 JSON 存入 messages 数组
- 监听 `chat:error`，显示错误提示
- 连接断开自动重连（Socket.IO 内置）
- 降级：Socket 连接失败时回退到原 POST 接口

**Chat.vue / MessageCard.vue**

- AI 消息在流式阶段显示纯文本（逐字出现动画）
- `chat:done` 后切换为结构化卡片渲染
- 流式过程中显示打字指示器

### 不做

语音流式、多房间广播、消息已读回执。

---

## Part 3：长期记忆 + 自动收藏错误句

### 现状

AI 只保留最近 10 条消息作为短期记忆。错误句不会自动收藏。

### 长期记忆

#### 数据库

新增 `learning_profiles` 表：

```sql
CREATE TABLE learning_profiles (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL UNIQUE,
  summary TEXT DEFAULT '',
  strengths TEXT DEFAULT '',
  weaknesses TEXT DEFAULT '',
  updated_at TIMESTAMP DEFAULT now()
);
```

新增迁移文件 `server-go/migrations/003_learning_profiles.sql`。

#### AI 服务

**新增 `app/services/memory.py`**

- `generate_summary(history, existing_summary)` 方法
- 读取最近 50 条消息 + 现有摘要，调用 LLM 生成新摘要
- Prompt：分析用户学习模式、常见错误、擅长领域
- 输出：`{ "summary": "...", "strengths": "...", "weaknesses": "..." }`

**改造 `app/api/chat.py`**

- `/api/chat/stream` 和 `/api/chat` 请求新增 `learning_profile` 可选字段
- 将 learning_profile 注入 system prompt，让 AI 了解用户特征
- 新增 `POST /api/memory/update` — 触发摘要更新
  - 请求：`{ "user_id": 1, "conversation_id": 123 }`
  - 从数据库取消息历史，调用 generate_summary，返回新摘要

#### 后端

**新增 `server-go/internal/memory/` 包**

- `model.go` — LearningProfile 模型
- `repository.go` — GetByUserID, Upsert
- `service.go` — GetProfile, TriggerUpdate（调用 Python `/api/memory/update`）

**改造 `chat/service.go`**

- SendMessage 时查询用户 learning_profile，传入 AI 请求
- 每隔 20 条消息自动触发一次摘要更新（判断当前消息数 % 20 == 0）

**新增 API**

- `GET /api/memory/profile` — 返回用户学习档案

### 自动收藏错误句

#### AI 服务

**改造 `app/prompts/system.py`**

- AI 输出 JSON 新增可选字段：`"correction": { "original": "...", "corrected": "...", "explanation": "..." }`
- 仅当用户表达有误时才填写 correction
- Prompt 明确要求：发现用户越南语错误时必须纠正并填写 correction

#### 后端

**改造 `chat/service.go`**

- 解析 AI 返回的 `AIMessageOutput`，新增 `Correction` 字段
- 如果 `Correction` 非空，自动调用 `SaveVocabulary`
- correction 中的 corrected + explanation 存入生词本

#### 前端

**MessageCard.vue**

- 如果 `correction` 字段存在，显示纠错卡片（橙色高亮样式）
- 显示：你说的 → 正确说法 → 解释
- 标注"已自动收藏到生词本"

### 不做

发音评分、学习路径推荐、课程生成。

---

## Part 4：Docker 部署

### 现状

docker-compose.yml 只有 postgres 和 redis，三个应用服务没有 Dockerfile，无 nginx。

### Dockerfile

**`web/Dockerfile`** — Vue 3 前端

- 多阶段构建：node:20-alpine 构建 → nginx:alpine 运行
- 构建阶段：`npm ci && npm run build`
- 运行阶段：拷贝 dist 到 nginx

**`server-go/Dockerfile`** — Go 后端

- 多阶段构建：golang:1.22-alpine 构建 → alpine 运行
- 构建阶段：`go build -o /app/server ./cmd/server/`
- 运行阶段：只拷贝二进制 + configs 目录

**`ai-service/Dockerfile`** — Python AI 服务

- 基于 python:3.12-slim
- `pip install -r requirements.txt`
- `uvicorn main:app --host 0.0.0.0 --port 8000`

### Nginx

**`nginx/nginx.conf`** — 反向代理

- `/` → web 服务（端口 3000）
- `/api/` → Go 后端（端口 8080）
- `/ws/` → Go 后端 WebSocket（Socket.IO upgrade）
- `/ws/` 路径 `proxy_read_timeout 300s`（流式输出长连接）

### Docker Compose

**改造 `docker-compose.yml`** — 完整 5 服务

```yaml
services:
  nginx:       # 端口 80，对外唯一入口
  web:         # 内部 3000
  server-go:   # 内部 8080
  ai-service:  # 内部 8000
  postgres:    # 内部 5432
  redis:       # 内部 6379
```

- 只有 nginx 暴露端口（80），其他服务内部通信
- `env_file: .env` 支持 `.env` 配置
- healthcheck
- 依赖关系：server-go 依赖 postgres + redis，nginx 依赖 web + server-go

**新增 `.env.example`** — 环境变量模板

- DATABASE_URL、REDIS_ADDR、JWT_SECRET
- SMTP_HOST、SMTP_PORT、SMTP_USER、SMTP_PASS
- OPENAI_API_KEY、OPENAI_BASE_URL
- STRIPE_SECRET_KEY、STRIPE_PRO_PRICE_ID、STRIPE_WEBHOOK_SECRET
- GOOGLE_CLIENT_ID

**改造 `configs/config.yaml`** — 支持环境变量覆盖

- 关键配置项读取 `os.Getenv`，环境变量优先，降级到 yaml 值

### 不做

Kubernetes、CI/CD pipeline、CDN、SSL（后续可加 certbot）。

---

## 验收标准

对照 MVP 规格上线验收清单：

- [x] 用户可注册/登录（邮箱 + 验证码 + Google）
- [x] 可选择学习场景并进入 AI 对话
- [x] AI 对话流式输出，结构化展示（越南语/中文/发音）
- [x] 可收藏生词到生词本（含自动收藏错误句）
- [x] 可播放越南语发音（浏览器 SpeechSynthesis）
- [x] 可查看历史对话
- [x] 免费版每日 20 条限流生效
- [x] Stripe 支付可完成 Pro 订阅
- [x] Docker Compose 一键部署
