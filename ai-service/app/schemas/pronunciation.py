from pydantic import BaseModel, Field
from typing import Optional


class PronunciationScoreRequest(BaseModel):
    expected_text: str = Field(min_length=1, max_length=500)
    user_text: str = Field(min_length=1, max_length=500)


class ToneError(BaseModel):
    char: str
    expected_tone: str
    recognized_tone: str


class ToneAnalysis(BaseModel):
    score: float
    errors: list[ToneError]
    summary: str


class WordDetail(BaseModel):
    type: str
    expected: str
    recognized: str


class WordAnalysis(BaseModel):
    score: float
    details: list[WordDetail]


class ScoreBreakdown(BaseModel):
    char_score: float
    tone_score: float
    word_score: float


class PronunciationScoreResponse(BaseModel):
    score: float
    expected: str
    recognized: str
    feedback: str
    details: list[dict]
    tone_analysis: Optional[ToneAnalysis] = None
    word_analysis: Optional[WordAnalysis] = None
    breakdown: Optional[ScoreBreakdown] = None


class TranscribeRequest(BaseModel):
    pass
