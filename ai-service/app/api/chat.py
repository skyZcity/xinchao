from fastapi import APIRouter, HTTPException
from fastapi.responses import StreamingResponse
import json

from app.schemas.output import ChatRequest, ChatResponse
from app.services.openai import chat_stream_with_ai
from app.services.workflow import run_chat_workflow

router = APIRouter(prefix="/api", tags=["chat"])

SSE_HEADERS = {
    "Cache-Control": "no-cache",
    "X-Accel-Buffering": "no",
    "Connection": "keep-alive",
}


@router.post("/chat", response_model=ChatResponse)
async def chat(request: ChatRequest):
    try:
        output = run_chat_workflow(request.model_dump())
        return ChatResponse(output=output)
    except Exception:
        raise HTTPException(status_code=500, detail="AI service error")


@router.post("/chat/stream")
async def chat_stream(request: ChatRequest):
    def generate():
        try:
            for chunk in chat_stream_with_ai(request.model_dump()):
                if isinstance(chunk, str):
                    data = json.dumps({"type": "token", "content": chunk}, ensure_ascii=False)
                    yield f"data: {data}\n\n"
                elif hasattr(chunk, 'model_dump'):
                    data = json.dumps({"type": "done", "full_response": chunk.model_dump()}, ensure_ascii=False)
                    yield f"data: {data}\n\n"
                else:
                    data = json.dumps({"type": "error", "message": "failed to parse AI response"}, ensure_ascii=False)
                    yield f"data: {data}\n\n"
                    return
        except Exception:
            data = json.dumps({"type": "error", "message": "AI service error"}, ensure_ascii=False)
            yield f"data: {data}\n\n"

    return StreamingResponse(
        generate(),
        media_type="text/event-stream",
        headers=SSE_HEADERS,
    )
