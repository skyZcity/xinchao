from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from app.api.chat import router as chat_router
from app.api.course import router as course_router
from app.api.grammar_exercise import router as grammar_exercise_router
from app.api.knowledge import router as knowledge_router
from app.api.memory import router as memory_router
from app.api.pronunciation import router as pronunciation_router

app = FastAPI(title="XinChao AI Service", version="0.4.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(chat_router)
app.include_router(course_router)
app.include_router(grammar_exercise_router)
app.include_router(knowledge_router)
app.include_router(memory_router)
app.include_router(pronunciation_router)


@app.get("/health")
async def health():
    return {"status": "ok"}
