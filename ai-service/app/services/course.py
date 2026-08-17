"""AI course generation service."""

import hashlib
import json
import time
from typing import Optional

from langchain_core.prompts import ChatPromptTemplate

from app.core.llm import create_llm
from app.schemas.course import Course, Lesson
from app.services.openai import _extract_json as _extract_json_braces

# Short-term cache for generated courses. LLM calls are expensive (200-800ms +
# token cost) and the output for a given (topic, level, lesson_count) is
# effectively deterministic from the user's perspective. Cached for 1 hour so
# repeated requests — e.g. a user re-generating the same lesson, or multiple
# users requesting a popular topic — hit the cache instead of the provider.
_COURSE_CACHE_TTL = 3600
_course_cache: dict[str, tuple[float, Course]] = {}


def _course_cache_key(topic: str, level: str, lesson_count: int) -> str:
    raw = f"topic={topic}|level={level}|count={lesson_count}"
    return hashlib.sha256(raw.encode()).hexdigest()


def _cache_get(key: str) -> Optional[Course]:
    entry = _course_cache.get(key)
    if entry is None:
        return None
    ts, course = entry
    if time.monotonic() - ts > _COURSE_CACHE_TTL:
        _course_cache.pop(key, None)
        return None
    return course


def _cache_set(key: str, course: Course) -> None:
    _course_cache[key] = (time.monotonic(), course)
    # Bound the cache size so a long-running process doesn't grow unbounded.
    # Evict the oldest half when we exceed the ceiling. Eviction order is
    # approximate (dict insertion order) — good enough for a soft cap.
    if len(_course_cache) > 256:
        keys = list(_course_cache.keys())[: len(_course_cache) // 2]
        for k in keys:
            _course_cache.pop(k, None)

COURSE_SYSTEM_PROMPT = """你是一位专业的越南语课程设计师。请根据用户指定的主题和水平，生成一套结构化的越南语学习课程。

要求：
1. 每节课围绕一个核心知识点
2. 包含越南语、中文翻译、发音标注
3. 包含语法说明
4. 包含例句（至少2个）
5. 包含练习题（至少2个）
6. 难度递进

输出严格的JSON格式：
{{
  "topic": "主题",
  "level": "难度",
  "lessons": [
    {{
      "title": "课程标题",
      "vietnamese": "核心越南语表达",
      "chinese": "中文翻译",
      "pronunciation": "发音标注",
      "grammar_note": "语法说明",
      "example_sentences": [
        {{"vietnamese": "越南语", "chinese": "中文", "pronunciation": "发音"}}
      ],
      "practice_questions": ["练习题1", "练习题2"]
    }}
  ]
}}
"""


def generate_course(topic: str, level: str = "beginner", lesson_count: int = 5) -> Course:
    """Generate a Vietnamese language learning course."""
    key = _course_cache_key(topic, level, lesson_count)
    cached = _cache_get(key)
    if cached is not None:
        return cached

    llm = create_llm(temperature=0.8, max_tokens=2000)

    user_prompt = f"请生成一套关于「{topic}」的越南语学习课程，难度：{level}，共{lesson_count}节课。"

    prompt = ChatPromptTemplate.from_messages(
        [("system", COURSE_SYSTEM_PROMPT), ("user", "{input}")]
    )
    chain = prompt | llm
    response = chain.invoke({"input": user_prompt})
    content = response.content

    try:
        data = json.loads(content)
        course = Course(**data)
    except json.JSONDecodeError:
        # The LLM may wrap its JSON in markdown fences or add trailing text.
        # Use a brace-counting extractor so nested objects (lessons with
        # example_sentences / practice_questions) are captured correctly — a
        # flat rfind("}") would over-extend if trailing prose contains braces.
        raw = _extract_json_braces(content)
        if raw is not None:
            course = Course(**json.loads(raw))
        else:
            raise

    _cache_set(key, course)
    return course
