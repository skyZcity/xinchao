from fastapi import APIRouter, HTTPException, UploadFile, File, Form

from app.schemas.pronunciation import (
    PronunciationScoreRequest,
    PronunciationScoreResponse,
)
from app.services.pronunciation import transcribe_audio, score_pronunciation

router = APIRouter(prefix="/api", tags=["pronunciation"])


@router.post("/pronunciation/score", response_model=PronunciationScoreResponse)
async def score_pronunciation_endpoint(request: PronunciationScoreRequest):
    try:
        result = score_pronunciation(request.expected_text, request.user_text)
        return PronunciationScoreResponse(
            score=result["score"],
            expected=request.expected_text,
            recognized=request.user_text,
            feedback=result["feedback"],
            details=result["details"],
        )
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/pronunciation/transcribe")
async def transcribe_endpoint(
    audio: UploadFile = File(...),
    language: str = Form(default="vi"),
):
    try:
        audio_bytes = await audio.read()
        text = transcribe_audio(audio_bytes, language)
        return {"text": text}
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/pronunciation/evaluate")
async def evaluate_endpoint(
    audio: UploadFile = File(...),
    expected_text: str = Form(...),
    language: str = Form(default="vi"),
):
    try:
        audio_bytes = await audio.read()
        recognized = transcribe_audio(audio_bytes, language)
        result = score_pronunciation(expected_text, recognized)
        return {
            "score": result["score"],
            "expected": expected_text,
            "recognized": recognized,
            "feedback": result["feedback"],
            "details": result["details"],
        }
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
