from pydantic import BaseModel


class PronunciationScoreRequest(BaseModel):
    expected_text: str
    user_text: str


class PronunciationScoreResponse(BaseModel):
    score: float
    expected: str
    recognized: str
    feedback: str
    details: list[dict]


class TranscribeRequest(BaseModel):
    pass
