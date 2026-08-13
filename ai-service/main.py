from fastapi import FastAPI, Request
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse

from app.api.chat import router as chat_router
from app.api.course import router as course_router
from app.api.grammar_exercise import router as grammar_exercise_router
from app.api.knowledge import router as knowledge_router
from app.api.memory import router as memory_router
from app.api.pronunciation import router as pronunciation_router

import logging
import time

logger = logging.getLogger("xinchao")

app = FastAPI(title="XinChao AI Service", version="0.4.0")

# Request logging: method, path, status, latency — useful for debugging slow
# LLM calls and spotting error spikes without grepping the access log.
@app.middleware("http")
async def log_requests(request: Request, call_next):
    start = time.perf_counter()
    response = await call_next(request)
    elapsed_ms = (time.perf_counter() - start) * 1000
    logger.info(
        "%s %s → %d (%.0fms)",
        request.method, request.url.path, response.status_code, elapsed_ms,
    )
    return response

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


@app.exception_handler(Exception)
async def global_exception_handler(request: Request, exc: Exception):
    """Catch unhandled exceptions so a single bad request can't crash the
    worker process — the AI service is a shared dependency for the whole stack."""
    logger.exception("unhandled exception on %s %s: %s", request.method, request.url.path, exc)
    return JSONResponse(
        status_code=500,
        content={"detail": "internal server error"},
    )
