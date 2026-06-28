from fastapi import APIRouter, HTTPException

from app.schemas.knowledge import (
    EmbeddingRequest,
    EmbeddingResponse,
)
from app.services.knowledge import generate_embeddings

router = APIRouter(prefix="/api", tags=["knowledge"])


@router.post("/embeddings", response_model=EmbeddingResponse)
async def create_embeddings(request: EmbeddingRequest):
    try:
        embeddings = generate_embeddings(request.texts)
        return EmbeddingResponse(embeddings=embeddings)
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
