"""Pronunciation scoring service with Vietnamese tone detection and detailed feedback."""

import difflib
import re
import unicodedata
from functools import lru_cache

from openai import (
    APIConnectionError,
    APITimeoutError,
    InternalServerError,
    RateLimitError,
)
from openai import OpenAI
from tenacity import retry, stop_after_attempt, wait_exponential

from app.core.config import settings

VIETNAMESE_TONES = {
    "\u0300": "huyền",   # grave
    "\u0301": "sắc",     # acute
    "\u0303": "ngã",     # tilde
    "\u0309": "hỏi",     # hook above
    "\u0323": "nặng",    # dot below
}

TONE_MARKS = {
    "huyền": "`",
    "sắc": "´",
    "ngã": "~",
    "hỏi": "?",
    "nặng": ".",
}

# Transient errors worth retrying with exponential backoff. Auth failures,
# invalid requests, and permission errors are excluded — retrying those only
# wastes time and pollutes logs.
_RETRYABLE_OPENAI_ERRORS = (
    APIConnectionError,
    APITimeoutError,
    RateLimitError,
    InternalServerError,
)


def _retry_if_openai_transient(exc: BaseException) -> bool:
    return isinstance(exc, _RETRYABLE_OPENAI_ERRORS)


@lru_cache(maxsize=1)
def _openai_client() -> OpenAI:
    """Return a cached OpenAI client so transcription/synthesis calls reuse
    the same HTTP connection pool instead of rebuilding it per request."""
    return OpenAI(
        api_key=settings.openai_api_key,
        base_url=settings.openai_base_url if settings.openai_base_url else None,
    )


# Pre-compiled regexes for normalize_vietnamese. Compiling once at module load
# instead of on every pronunciation-score call avoids repeated pattern parsing
# on the hot scoring path (every voice-follow-along attempt).
_RE_NON_VI_CHARS = re.compile(r"[^\w\s\u0300\u0301\u0303\u0309\u0323]")
_RE_WHITESPACE = re.compile(r"\s+")


def normalize_vietnamese(text: str) -> str:
    """Normalize Vietnamese text for comparison."""
    text = unicodedata.normalize("NFC", text)
    text = text.strip().lower()
    text = _RE_NON_VI_CHARS.sub("", text)
    text = _RE_WHITESPACE.sub(" ", text)
    return text.strip()


def extract_tones(text: str) -> list[dict]:
    """Extract tone information from Vietnamese text.

    Vietnamese text from keyboards and most systems is NFC-normalized, where
    accented vowels are single precomposed codepoints (e.g. U+00E0 "à",
    category "Ll") rather than base + combining mark. We therefore NFD-decompose
    first so that tone diacritics appear as standalone combining marks (category
    "Mn") that can be identified by position.
    """
    text = unicodedata.normalize("NFD", text)
    tones = []
    for i, char in enumerate(text):
        if unicodedata.category(char) == "Mn" and char in VIETNAMESE_TONES:
            name = VIETNAMESE_TONES[char]
            # In NFD the base character immediately precedes the combining mark.
            base_char = text[i - 1] if i > 0 else "?"
            tones.append({
                "position": i,
                "tone": name,
                "mark": TONE_MARKS.get(name, char),
                "base_char": base_char,
            })
    return tones


def word_tokenize(text: str) -> list[str]:
    """Simple Vietnamese word tokenization."""
    return text.split()


def score_tone_accuracy(expected: str, recognized: str) -> dict:
    """Compare tone usage between expected and recognized text."""
    expected_tones = extract_tones(expected)
    recognized_tones = extract_tones(recognized)

    if not expected_tones and not recognized_tones:
        return {"tone_score": 100.0, "tone_errors": [], "tone_summary": "无声调要求"}

    if not expected_tones:
        return {"tone_score": 100.0, "tone_errors": [], "tone_summary": "原文无声调标注"}

    matched = 0
    errors = []

    for exp_tone in expected_tones:
        found = False
        for rec_tone in recognized_tones:
            if exp_tone["base_char"] == rec_tone["base_char"]:
                if exp_tone["tone"] == rec_tone["tone"]:
                    matched += 1
                else:
                    errors.append({
                        "char": exp_tone["base_char"],
                        "expected_tone": exp_tone["tone"],
                        "recognized_tone": rec_tone["tone"],
                    })
                found = True
                break
        if not found:
            errors.append({
                "char": exp_tone["base_char"],
                "expected_tone": exp_tone["tone"],
                "recognized_tone": "缺失",
            })

    total = len(expected_tones)
    tone_score = round((matched / total) * 100, 1) if total > 0 else 100.0

    if tone_score >= 90:
        summary = "声调准确！"
    elif tone_score >= 70:
        summary = "声调基本正确，个别需要调整。"
    elif tone_score >= 50:
        summary = "声调有较多错误，建议重点练习声调。"
    else:
        summary = "声调错误较多，请仔细听示范中的声调。"

    return {
        "tone_score": tone_score,
        "tone_errors": errors,
        "tone_summary": summary,
    }


def score_word_level(expected: str, recognized: str) -> dict:
    """Word-level comparison for more meaningful feedback."""
    exp_words = word_tokenize(expected)
    rec_words = word_tokenize(recognized)

    matcher = difflib.SequenceMatcher(None, exp_words, rec_words)
    similarity = matcher.ratio()

    word_details = []
    for tag, i1, i2, j1, j2 in matcher.get_opcodes():
        if tag == "equal":
            for idx in range(i1, i2):
                word_details.append({
                    "type": "correct",
                    "expected": exp_words[idx],
                    "recognized": rec_words[j1 + (idx - i1)],
                })
        elif tag == "replace":
            exp_part = " ".join(exp_words[i1:i2])
            rec_part = " ".join(rec_words[j1:j2])
            word_details.append({
                "type": "replace",
                "expected": exp_part,
                "recognized": rec_part,
            })
        elif tag == "delete":
            for idx in range(i1, i2):
                word_details.append({
                    "type": "missing",
                    "expected": exp_words[idx],
                    "recognized": "",
                })
        elif tag == "insert":
            for idx in range(j1, j2):
                word_details.append({
                    "type": "extra",
                    "expected": "",
                    "recognized": rec_words[idx],
                })

    return {
        "word_similarity": round(similarity * 100, 1),
        "word_details": word_details,
        "expected_word_count": len(exp_words),
        "recognized_word_count": len(rec_words),
    }


def score_pronunciation(expected: str, recognized: str, language: str = "vi") -> dict:
    """Score pronunciation with language-appropriate comparison."""
    expected_clean = normalize_vietnamese(expected)
    recognized_clean = normalize_vietnamese(recognized)

    if not expected_clean or not recognized_clean:
        return {
            "score": 0.0,
            "feedback": "无法评分：输入为空",
            "details": [],
            "tone_analysis": None,
            "word_analysis": None,
        }

    char_matcher = difflib.SequenceMatcher(None, expected_clean, recognized_clean)
    char_similarity = char_matcher.ratio()

    word_result = score_word_level(expected_clean, recognized_clean)

    char_score = char_similarity * 100
    word_score = word_result["word_similarity"]
    tone_result = score_tone_accuracy(expected, recognized) if language == "vi" else None
    if tone_result is not None:
        score = round(
            char_score * 0.4
            + tone_result["tone_score"] * 0.3
            + word_score * 0.3,
            1,
        )
    else:
        score = round(char_score * 0.55 + word_score * 0.45, 1)

    details = []
    for tag, i1, i2, j1, j2 in char_matcher.get_opcodes():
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

    feedback_parts = []
    if score >= 90:
        feedback_parts.append("发音非常准确！继续保持！")
    elif score >= 70:
        feedback_parts.append("发音不错，有一些小错误需要注意。")
    elif score >= 50:
        feedback_parts.append("发音需要改进，建议多练习。")
    else:
        feedback_parts.append("发音差距较大，建议重新听一遍再尝试。")

    if tone_result and tone_result["tone_errors"]:
        feedback_parts.append(tone_result["tone_summary"])

    if word_result["word_similarity"] < 70:
        feedback_parts.append("部分词汇识别不完整，请注意完整发音。")

    return {
        "score": score,
        "feedback": " ".join(feedback_parts),
        "details": details,
        "tone_analysis": {
            "score": tone_result["tone_score"],
            "errors": tone_result["tone_errors"],
            "summary": tone_result["tone_summary"],
        } if tone_result else None,
        "word_analysis": {
            "score": word_result["word_similarity"],
            "details": word_result["word_details"],
        },
        "breakdown": {
            "char_score": round(char_score, 1),
            "word_score": word_score,
            **({"tone_score": tone_result["tone_score"]} if tone_result else {}),
        },
    }


@retry(
    stop=stop_after_attempt(3),
    wait=wait_exponential(multiplier=1, min=2, max=8),
    retry=_retry_if_openai_transient,
    reraise=True,
)
def transcribe_audio(
    audio_bytes: bytes,
    language: str = "vi",
    filename: str = "audio.wav",
    content_type: str = "audio/wav",
) -> str:
    """Transcribe audio using OpenAI Whisper API."""
    client = _openai_client()

    response = client.audio.transcriptions.create(
        model="whisper-1",
        file=(filename, audio_bytes, content_type),
        language=language,
    )
    return response.text


def synthesize_speech(text: str, language: str = "vi") -> bytes:
    """Synthesize a short learning phrase with the configured OpenAI-compatible API."""
    client = _openai_client()
    voice_by_language = {
        "vi": "nova",
        "ja": "shimmer",
        "en": "fable",
    }
    instructions_by_language = {
        "vi": "Nói rõ ràng và chậm rãi, như đang dạy một người học ngôn ngữ.",
        "ja": "はっきりとゆっくり話してください。言語学習者に教えているように。",
        "en": "Speak clearly and naturally, as if teaching a language learner. Use a warm, friendly tone.",
    }
    # Try gpt-4o-tts first (better quality), fall back to gpt-4o-mini-tts
    for model in ["gpt-4o-tts", "gpt-4o-mini-tts"]:
        try:
            kwargs: dict = {
                "model": model,
                "voice": voice_by_language.get(language, "fable"),
                "input": text,
                "response_format": "mp3",
            }
            # gpt-4o-tts supports instructions parameter
            if model == "gpt-4o-tts":
                kwargs["instructions"] = instructions_by_language.get(language, "")
            response = client.audio.speech.create(**kwargs)
            return response.read()
        except _RETRYABLE_OPENAI_ERRORS:
            # Transient error on the primary model — fall back to the mini model
            # before giving up. If the mini model also hits a transient error,
            # re-raise so the retry decorator can attempt again.
            if model == "gpt-4o-mini-tts":
                raise
            continue
        except Exception:
            # Non-retryable (auth, bad request, etc.) — no point trying the
            # fallback model with the same bad credentials/request.
            raise
    return b""  # unreachable
