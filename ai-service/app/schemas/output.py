from pydantic import BaseModel


class AIMessageOutput(BaseModel):
    """Structured output from AI Vietnamese teacher."""
    vietnamese: str
    chinese: str
    pronunciation: str
    explanation: str
    grammar: str
    next_question: str


class ChatRequest(BaseModel):
    """Request from Go service."""
    user_id: int
    conversation_id: int
    scene: str
    message: str
    history: list[dict]


class ChatResponse(BaseModel):
    """Response to Go service."""
    output: AIMessageOutput