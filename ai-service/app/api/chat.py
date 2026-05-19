from fastapi import APIRouter, HTTPException

from app.schemas.output import ChatRequest, ChatResponse
from app.services.openai import chat_with_ai

router = APIRouter(prefix="/api", tags=["chat"])


@router.post("/chat", response_model=ChatResponse)
async def chat(request: ChatRequest):
    """Chat endpoint - returns structured AI response."""
    try:
        output = chat_with_ai(request.model_dump())
        return ChatResponse(output=output)
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))