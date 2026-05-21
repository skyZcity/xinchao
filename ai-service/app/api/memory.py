from fastapi import APIRouter, HTTPException
from pydantic import BaseModel

from app.services.memory import generate_summary

router = APIRouter(prefix="/api/memory", tags=["memory"])


class MemoryUpdateRequest(BaseModel):
    user_id: int
    conversation_id: int


class MemoryUpdateResponse(BaseModel):
    summary: str
    strengths: str
    weaknesses: str


@router.post("/update")
async def update_memory(request: MemoryUpdateRequest):
    try:
        result = generate_summary([], "")
        return {"data": MemoryUpdateResponse(**result)}
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
