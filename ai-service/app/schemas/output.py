from pydantic import BaseModel, Field
from typing import Optional


class Correction(BaseModel):
    original: str
    corrected: str
    explanation: str


class AIMessageOutput(BaseModel):
    vietnamese: str
    chinese: str
    pronunciation: str
    explanation: str
    grammar: str
    next_question: str
    correction: Optional[Correction] = None


class LearningProfile(BaseModel):
    summary: str = ""
    strengths: str = ""
    weaknesses: str = ""


class LLMConfig(BaseModel):
    api_key: str = ""
    base_url: str = ""
    model: str = ""


class RAGChunk(BaseModel):
    content: str
    score: float = 0.0
    source_id: int = 0


class ChatRequest(BaseModel):
    user_id: int
    conversation_id: int
    scene: str = Field(max_length=50)
    message: str = Field(min_length=1, max_length=2000)
    history: list[dict] = Field(default_factory=list, max_length=20)
    learning_profile: Optional[LearningProfile] = None
    llm_config: Optional[LLMConfig] = None
    rag_context: Optional[list[RAGChunk]] = None


class ChatResponse(BaseModel):
    output: AIMessageOutput


class StreamToken(BaseModel):
    type: str
    content: Optional[str] = None
    full_response: Optional[AIMessageOutput] = None
    message: Optional[str] = None
