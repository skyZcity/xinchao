from fastapi import APIRouter, HTTPException
from pydantic import BaseModel

from app.services.memory import generate_summary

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
        result = generate_summary(history, "")
        return {"data": MemoryUpdateResponse(**result)}
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
