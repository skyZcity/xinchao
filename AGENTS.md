# AGENTS.md

## Project Overview

Vietnamese AI Learning Platform (越南语 AI 陪练) — "XinChao". Full-stack app: Vue 3 frontend, Go API backend, Python AI service.

## Quick Start

```bash
# Docker (recommended)
cp .env.example .env  # Edit secrets
docker compose up -d

# Local dev
docker compose up -d postgres redis
cd server-go && go run ./cmd/server/  # Go backend on :8080
cd web && pnpm dev                      # Vue frontend on :3000
cd ai-service && uvicorn main:app --port 8000  # Python AI on :8000
```

## Key Commands

### Frontend (web/)
```bash
pnpm install          # Install deps
pnpm dev              # Dev server (port 3000)
pnpm build            # Type-check + build (vue-tsc -b && vite build)
```
- Uses `pnpm` (not npm/yarn)
- Element Plus auto-imported via `unplugin-auto-import` and `unplugin-vue-components`
- Dev proxy: `/api` → `:8080`, `/ws` → `ws://:8080`
- Proxy target hardcoded to `192.168.31.171` in `web/vite.config.ts` — change for your environment

### Go Backend (server-go/)
```bash
go run ./cmd/server/  # Starts on port 8080
go build ./cmd/server/
```
- Config: `server-go/configs/config.yaml` (YAML, env vars override)
- Env override pattern: `DATABASE_HOST`, `REDIS_HOST`, `JWT_SECRET`, `AI_SERVICE_URL`, etc.
- Migrations: `server-go/migrations/*.sql` (applied via Docker init scripts)
- Entry: `server-go/cmd/server/main.go`

### Python AI Service (ai-service/)
```bash
uvicorn main:app --port 8000
```
- Deps: `ai-service/requirements.txt` (FastAPI, LangChain, LangGraph)
- Uses OpenAI-compatible SDK (`OPENAI_BASE_URL`, `OPENAI_API_KEY`)

## Architecture Notes

- **Socket.IO streaming**: Go backend (`server-go/internal/ws/`) proxies AI responses via Socket.IO to frontend. Path: `/ws/chat`
- **Config layering**: YAML config → env var overrides. AI service URL: `AI_SERVICE_URL` takes precedence over `OPENAI_BASE_URL`
- **Auth**: JWT tokens + email verification codes (Redis-backed, rate-limited)
- **Nginx**: Production uses `nginx/nginx.conf` as reverse proxy on port 80

## Gotchas

- `config.yaml` has hardcoded IP `192.168.31.171` for local dev — override via env vars
- No lint/test/typecheck scripts in `web/package.json` — only `dev`, `build`, `preview`
- Go backend reads `configs/config.yaml` from working directory
- Python service uses `.env` via `python-dotenv`
- PostgreSQL init scripts run from `server-go/migrations/` on first container start

## Directory Structure

```
├── web/                    # Vue 3 SPA (TypeScript)
│   ├── src/                # App source
│   └── vite.config.ts      # Dev proxy config
├── server-go/              # Go API
│   ├── cmd/server/         # Entry point
│   ├── internal/           # Domain packages (auth, chat, stats, etc.)
│   ├── configs/            # YAML config
│   └── migrations/         # SQL init scripts
├── ai-service/             # Python AI (FastAPI + LangChain)
├── nginx/                  # Reverse proxy config
└── docker-compose.yml      # Full stack orchestration
```
