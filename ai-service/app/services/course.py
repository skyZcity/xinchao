"""AI course generation service."""

import json

from app.core.llm import create_llm
from app.schemas.course import Course, Lesson
from app.services.openai import _extract_json as _extract_json_braces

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
    llm = create_llm(temperature=0.8, max_tokens=2000)

    user_prompt = f"请生成一套关于「{topic}」的越南语学习课程，难度：{level}，共{lesson_count}节课。"

    messages = [
        {"role": "system", "content": COURSE_SYSTEM_PROMPT},
        {"role": "user", "content": user_prompt},
    ]

    response = llm.invoke(messages)
    content = response.content

    try:
        data = json.loads(content)
        return Course(**data)
    except json.JSONDecodeError:
        # The LLM may wrap its JSON in markdown fences or add trailing text.
        # Use a brace-counting extractor so nested objects (lessons with
        # example_sentences / practice_questions) are captured correctly — a
        # flat rfind("}") would over-extend if trailing prose contains braces.
        raw = _extract_json_braces(content)
        if raw is not None:
            return Course(**json.loads(raw))
        raise
