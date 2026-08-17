from fastapi import APIRouter, HTTPException
from functools import partial
import logging
from pydantic import BaseModel

from starlette.concurrency import run_in_threadpool

from app.services.memory import generate_summary

logger = logging.getLogger("xinchao")

router = APIRouter(prefix="/api/memory", tags=["memory"])


class HistoryMessage(BaseModel):
    role: str
    content: str


class MemoryUpdateRequest(BaseModel):
    user_id: int
    conversation_id: int
    history: list[HistoryMessage] = []


class MemoryUpdateResponse(BaseModel):
    summary: str
    strengths: str
    weaknesses: str


@router.post("/update")
async def update_memory(request: MemoryUpdateRequest):
    try:
        history = [{"role": m.role, "content": m.content} for m in request.history]
        # generate_summary is synchronous and calls the LLM — run it in a
        # threadpool so it doesn't block the asyncio event loop while waiting.
        result = await run_in_threadpool(partial(generate_summary, history, ""))
        return {"data": MemoryUpdateResponse(**result)}
    except Exception as e:
        logger.exception("memory update failed")
        raise HTTPException(status_code=500, detail=str(e))
