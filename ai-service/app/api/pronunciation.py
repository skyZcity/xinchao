from fastapi import APIRouter, HTTPException, UploadFile, File, Form

from app.schemas.pronunciation import (
    PronunciationScoreRequest,
    PronunciationScoreResponse,
)
from app.services.pronunciation import transcribe_audio, score_pronunciation

router = APIRouter(prefix="/api", tags=["pronunciation"])

MAX_AUDIO_SIZE = 25 * 1024 * 1024  # 25MB (Whisper API limit)


async def _read_audio_limited(audio: UploadFile) -> bytes:
    """Read audio file with size limit."""
    audio_bytes = await audio.read()
    if len(audio_bytes) > MAX_AUDIO_SIZE:
        raise HTTPException(
            status_code=413,
            detail=f"Audio file too large (max {MAX_AUDIO_SIZE // 1024 // 1024}MB)"
        )
    return audio_bytes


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
        audio_bytes = await _read_audio_limited(audio)
        text = transcribe_audio(audio_bytes, language)
        return {"text": text}
    except HTTPException:
        raise
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/pronunciation/evaluate")
async def evaluate_endpoint(
    audio: UploadFile = File(...),
    expected_text: str = Form(...),
    language: str = Form(default="vi"),
):
    try:
        audio_bytes = await _read_audio_limited(audio)
        recognized = transcribe_audio(audio_bytes, language)
        result = score_pronunciation(expected_text, recognized)
        return {
            "score": result["score"],
            "expected": expected_text,
            "recognized": recognized,
            "feedback": result["feedback"],
            "details": result["details"],
        }
    except HTTPException:
        raise
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
