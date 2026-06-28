# CLAUDE.md

## Project

Vietnamese AI Learning Platform (越南语 AI 陪练) — "XinChao"

## Tech Stack

- **Frontend:** Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router
- **Backend:** Go + Gin + GORM + Redis + JWT + Socket.IO
- **AI Service:** Python + FastAPI + LangChain + LangGraph + OpenAI Compatible SDK
- **Database:** PostgreSQL 16 + pgvector (vector search)
- **Deploy:** Docker Compose + Nginx reverse proxy

## Project Structure

```
xinchao/
├── web/                    # Vue 3 SPA frontend
│   ├── src/
│   │   ├── api/           # API modules (auth, chat, vocabulary, stats, membership, settings, knowledge, pronunciation, gamification, course)
│   │   ├── components/    # Shared components (AppHeader, MessageCard, PronunciationCard, FollowAlongCard)
│   │   ├── hooks/         # Composables (useChat, useAuth)
│   │   ├── views/         # Pages (Home, Login, Scenes, Chat, Vocabulary, Stats, Membership, Profile, Settings, Knowledge, DailyTasks, Course)
│   │   ├── stores/        # Pinia stores
│   │   └── router/        # Vue Router config
│   └── vite.config.ts     # Dev proxy config
├── server-go/              # Go API backend
│   ├── cmd/server/         # Entry point
│   ├── internal/
│   │   ├── auth/           # Auth (JWT, email verify, Google login)
│   │   ├── chat/           # Chat (conversation, message, AI client, Socket.IO stream)
│   │   ├── config/         # Config loader (YAML + env overrides)
│   │   ├── course/         # Course generation proxy
│   │   ├── gamification/   # Daily tasks, achievements, points/levels
│   │   ├── knowledge/      # Knowledge base (CRUD, vector search)
│   │   ├── membership/     # Membership/Stripe
│   │   ├── memory/         # Learning profiles (long-term memory)
│   │   ├── middleware/      # Auth, CORS, rate limiter
│   │   ├── pronunciation/  # Pronunciation scoring proxy
│   │   ├── settings/       # User LLM settings
│   │   ├── stats/          # Learning statistics
│   │   ├── user/           # User CRUD
│   │   └── ws/             # Socket.IO WebSocket handler
│   ├── migrations/         # SQL init scripts (001-006)
│   └── configs/            # config.yaml
├── ai-service/             # Python AI service
│   ├── app/
│   │   ├── api/            # Routes (chat, knowledge, memory, pronunciation, course)
│   │   ├── core/           # Config + LLM factory
│   │   ├── prompts/        # System prompts
│   │   ├── schemas/        # Pydantic models
│   │   └── services/       # Business logic (openai, knowledge, pronunciation, course, memory, workflow)
│   ├── main.py             # FastAPI app
│   └── requirements.txt
├── nginx/                  # Reverse proxy config
└── docker-compose.yml      # Full stack orchestration
```

## Development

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

### Go Backend (server-go/)
```bash
go run ./cmd/server/  # Starts on port 8080
go build ./cmd/server/
```

### Python AI Service (ai-service/)
```bash
uvicorn main:app --port 8000
```

## Current Status

Phase 1-5 all completed. Full MVP + enhancements:

- **Auth**: Email verification code, Google OAuth, JWT
- **AI Chat**: 6 scenes, Socket.IO streaming, structured JSON, LangGraph workflow
- **RAG Knowledge Base**: pgvector, embedding generation, knowledge management UI, integrated into chat flow
- **Learning Features**: Vocabulary, stats, learning profiles, auto-correction
- **Membership**: Free/Pro plans, Stripe checkout, message limits
- **Pronunciation**: Whisper transcription, pronunciation scoring, recording UI, voice follow-along
- **Gamification**: Daily tasks, achievements, points/levels
- **AI Course Generation**: Auto-create lessons by topic
- **User LLM Settings**: Custom API Key/Base URL/Model per user
- **Docker Deployment**: 5 services + nginx reverse proxy

## Architecture Notes

- **Socket.IO streaming**: Go backend proxies AI responses via Socket.IO to frontend. Path: `/ws/chat`
- **Config layering**: YAML config → env var overrides. `AI_SERVICE_URL` takes precedence
- **LangGraph workflow**: `build_context → invoke_llm → handle_response`
- **RAG integration**: Knowledge chunks injected into system prompt during chat
- **Pronunciation scoring**: Whisper transcription + text similarity comparison

## API Routes

| Group | Routes |
|-------|--------|
| Auth | POST /api/auth/login, /google, /verify |
| User | GET/PUT /api/user/profile |
| Chat | POST /api/chat/session, /send; GET /api/chat/conversation/:id, /conversations |
| Vocabulary | GET/POST /api/vocabulary |
| Stats | GET /api/stats/summary, /daily |
| Membership | GET /api/membership; POST /api/membership/checkout, /webhook |
| Memory | GET /api/memory/profile |
| Settings | GET/PUT /api/settings/llm |
| Knowledge | CRUD /api/knowledge/sources; POST /api/knowledge/import, /search |
| Pronunciation | POST /api/pronunciation/score, /evaluate |
| Gamification | GET /api/gamification/tasks, /achievements, /points |
| Course | POST /api/course/generate |
| WebSocket | GET/POST /ws/chat (Socket.IO) |

## Database Migrations

| File | Tables |
|------|--------|
| 001_init.sql | users, conversations, messages, vocabulary, subscriptions |
| 002_learning_stats.sql | learning_stats, daily_stats |
| 003_learning_profiles.sql | learning_profiles |
| 004_user_llm_settings.sql | user_llm_settings |
| 005_knowledge_base.sql | knowledge_sources, knowledge_chunks (pgvector) |
| 006_gamification.sql | daily_tasks, achievements, user_points |

## Gotchas

- `config.yaml` has hardcoded IP for local dev — override via env vars
- Go backend reads `configs/config.yaml` from working directory
- Python service uses `.env` via `python-dotenv`
- PostgreSQL init scripts run from `server-go/migrations/` on first container start
- Browser SpeechSynthesis for TTS (quality varies by browser)
- pgvector image: `pgvector/pgvector:pg16`
