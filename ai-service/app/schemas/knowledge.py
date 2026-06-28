from typing import Optional

from pydantic import BaseModel


class EmbeddingRequest(BaseModel):
    texts: list[str]


class EmbeddingResponse(BaseModel):
    embeddings: list[list[float]]


class RAGQueryRequest(BaseModel):
    query: str
    user_id: int
    limit: int = 5


class RAGChunk(BaseModel):
    content: str
    score: float
    source_id: int


class RAGQueryResponse(BaseModel):
    chunks: list[RAGChunk]
