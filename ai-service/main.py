from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

app = FastAPI(title="XinChao AI Service", version="0.1.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)


@app.get("/health")
async def health():
    return {"status": "ok"}


@app.post("/api/chat")
async def chat(request: dict):
    """Placeholder — will be implemented in Phase 2."""
    return {
        "vietnamese": "Xin chào",
        "chinese": "你好",
        "pronunciation": "sin chao",
        "explanation": "用于打招呼",
        "grammar": "基础问候语",
        "next_question": "你可以试着回复：你好，很高兴见到你",
    }