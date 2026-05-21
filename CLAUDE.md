# CLAUDE.md

## Project

Vietnamese AI Learning Platform (越南语 AI 陪练) — "XinChao"

## Tech Stack

- **Frontend:** Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router + VueQuery
- **Backend:** Go + Gin + GORM + Redis + JWT + WebSocket
- **AI Service:** Python + FastAPI + LangGraph + OpenAI Compatible SDK
- **Database:** PostgreSQL
- **Deploy:** Docker Compose

## Project Structure

```
xinchao/
├── web/                # Vue 3 SPA frontend
├── server-go/          # Go API backend
├── ai-service/         # Python AI service
└── docker-compose.yml
```

## Development

```bash
# Option 1: Full stack via Docker (recommended)
cp .env.example .env  # Edit values
docker compose up -d

# Option 2: Local development
docker compose up -d postgres redis
cd server-go && go run ./cmd/server/
cd web && npm run dev
cd ai-service && uvicorn main:app --port 8000
```

## Key Ports

- Frontend: http://localhost:3000
- Go API: http://localhost:8080
- Python AI: http://localhost:8000
- PostgreSQL: localhost:5432
- Redis: localhost:6379

## Current Status

Phase 1 (Foundation & Auth) — completed:
- Project structure initialized
- Docker Compose with PostgreSQL + Redis
- Go backend with auth service (JWT, email verification code, Google login)
- Vue 3 frontend with landing page, login, scenes selection
- Python AI service with OpenAI integration

Phase 2 (AI Chat & Conversation) — completed:
- Chat with AI (6 scenes, short-term memory, structured JSON output)
- WebSocket streaming via Socket.IO (token-by-token output)
- Conversation list and history
- Vocabulary save/list with auto-correction saving

Phase 3 (Learning Stats & Membership) — completed:
- Learning stats (daily conversations/messages/vocabulary, streak)
- Membership with free/pro plans, Stripe checkout
- Message limit enforcement (20/day for free users)
- Stats and membership wired into chat flow

Phase 4 (Full MVP Completion) — completed:
- Email verification code login (SMTP + Redis, crypto-secure, brute-force protected)
- WebSocket streaming (Socket.IO + SSE from AI service, HTTP fallback)
- Long-term memory (learning profile, periodic AI summary every 20 messages)
- Auto-correction saving (AI detects errors via `correction` field, auto-saves to vocabulary)
- Docker deployment (Dockerfiles + nginx reverse proxy + full docker-compose with .env)
- Environment variable config override

Known limitations:
- Browser SpeechSynthesis for TTS (quality varies by browser)
- LangGraph in requirements but not used in AI service