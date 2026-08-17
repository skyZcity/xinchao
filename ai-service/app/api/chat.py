from fastapi import APIRouter, HTTPException
from fastapi.responses import StreamingResponse
import json
import logging
from functools import partial

from app.schemas.output import ChatRequest, ChatResponse
from app.services.openai import chat_stream_with_ai
from app.services.workflow import run_chat_workflow

logger = logging.getLogger("xinchao")

router = APIRouter(prefix="/api", tags=["chat"])

SSE_HEADERS = {
    "Cache-Control": "no-cache",
    "X-Accel-Buffering": "no",
    "Connection": "keep-alive",
}


@router.post("/chat", response_model=ChatResponse)
async def chat(request: ChatRequest):
    try:
        # run_chat_workflow is synchronous and calls the LLM — run it in a
        # threadpool so it doesn't block the asyncio event loop while waiting,
        # which would stall other concurrent requests to this worker.
        from starlette.concurrency import run_in_threadpool
        output = await run_in_threadpool(partial(run_chat_workflow, request.model_dump()))
        return ChatResponse(output=output)
    except Exception:
        logger.exception("chat workflow failed")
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
            logger.exception("chat stream failed")
            data = json.dumps({"type": "error", "message": "AI service error"}, ensure_ascii=False)
            yield f"data: {data}\n\n"

    return StreamingResponse(
        generate(),
        media_type="text/event-stream",
        headers=SSE_HEADERS,
    )
