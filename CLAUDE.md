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
# Start infrastructure
docker compose up -d

# Go server (requires Go installation)
cd server-go && go run ./cmd/server/

# Vue frontend
cd web && npm run dev

# Python AI service
cd ai-service && uvicorn main:app --port 8000
```

## Key Ports

- Frontend: http://localhost:3000
- Go API: http://localhost:8080
- Python AI: http://localhost:8000
- PostgreSQL: localhost:5432
- Redis: localhost:6379

## Current Status

Phase 1 (Foundation & Auth) completed:
- ✅ Project structure initialized
- ✅ Docker Compose with PostgreSQL + Redis
- ✅ Go backend with auth service (JWT, email login, Google login)
- ✅ Vue 3 frontend with landing page, login, scenes selection
- ✅ Python AI service placeholder

Phase 2 (AI Chat & Conversation) - Pending