"""Pronunciation scoring service using Whisper and text comparison."""

import difflib
from openai import OpenAI

from app.core.config import settings


def transcribe_audio(audio_bytes: bytes, language: str = "vi") -> str:
    """Transcribe audio using OpenAI Whisper API."""
    client = OpenAI(
        api_key=settings.openai_api_key,
        base_url=settings.openai_base_url if settings.openai_base_url else None,
    )

    response = client.audio.transcriptions.create(
        model="whisper-1",
        file=("audio.wav", audio_bytes, "audio/wav"),
        language=language,
    )
    return response.text


def score_pronunciation(expected: str, recognized: str) -> dict:
    """Score pronunciation by comparing expected and recognized text."""
    expected_clean = expected.strip().lower()
    recognized_clean = recognized.strip().lower()

    if not expected_clean or not recognized_clean:
        return {
            "score": 0.0,
            "feedback": "无法评分：输入为空",
            "details": [],
        }

    matcher = difflib.SequenceMatcher(None, expected_clean, recognized_clean)
    similarity = matcher.ratio()
    score = round(similarity * 100, 1)

    details = []
    for tag, i1, i2, j1, j2 in matcher.get_opcodes():
        if tag == "equal":
            details.append({
                "type": "correct",
                "expected": expected[i1:i2],
                "recognized": recognized[j1:j2],
            })
        elif tag == "replace":
            details.append({
                "type": "replace",
                "expected": expected[i1:i2],
                "recognized": recognized[j1:j2],
            })
        elif tag == "delete":
            details.append({
                "type": "missing",
                "expected": expected[i1:i2],
                "recognized": "",
            })
        elif tag == "insert":
            details.append({
                "type": "extra",
                "expected": "",
                "recognized": recognized[j1:j2],
            })

    if score >= 90:
        feedback = "发音非常准确！继续保持！"
    elif score >= 70:
        feedback = "发音不错，有一些小错误需要注意。"
    elif score >= 50:
        feedback = "发音需要改进，建议多练习。"
    else:
        feedback = "发音差距较大，建议重新听一遍再尝试。"

    return {
        "score": score,
        "feedback": feedback,
        "details": details,
    }
