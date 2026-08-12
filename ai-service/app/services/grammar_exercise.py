import json

from app.core.llm import create_llm
from app.schemas.grammar_exercise import (
    Exercise,
    GrammarExample,
    GrammarExerciseRequest,
    GrammarExerciseResponse,
)
from app.services.openai import _extract_json as _extract_json_braces

SYSTEM_PROMPT = """你是一个语言教学专家。根据给定的语法点，生成练习题。

## 输入
- 语法点标题、结构模式、解释、例句

## 输出要求
生成 3 道练习题，严格按以下 JSON 格式输出：

```json
{{
  "exercises": [
    {{
      "type": "fill_blank",
      "question": "带空格的句子（用 ___ 表示空格）",
      "options": ["选项A", "选项B", "选项C", "选项D"],
      "answer": "正确答案",
      "explanation": "解释为什么选这个"
    }},
    {{
      "type": "sentence_build",
      "question": "造句提示，如：用所学语法翻译以下句子",
      "options": [],
      "answer": "正确造句",
      "explanation": "解释语法要点"
    }},
    {{
      "type": "error_correction",
      "question": "包含语法错误的句子",
      "options": [],
      "answer": "纠正后的句子",
      "explanation": "解释错误原因"
    }}
  ]
}}
```

## 规则
1. fill_blank 必须有 4 个 options，其中只有 1 个正确
2. 难度适合初学者
3. 例句要贴近日常生活
4. 解释用中文
5. 只输出 JSON，不要其他内容"""


def _extract_json(text: str) -> dict | None:
    """Extract a JSON object from LLM output, falling back to brace-counting
    when the response is wrapped in markdown fences or padded with prose."""
    # Try direct parse first (fast path for well-behaved responses).
    try:
        return json.loads(text)
    except json.JSONDecodeError:
        pass

    # Reuse the robust brace-counting extractor from the chat service so
    # nested objects (e.g. exercises with options/explanation) are captured.
    raw = _extract_json_braces(text)
    if raw is None:
        return None
    try:
        return json.loads(raw)
    except json.JSONDecodeError:
        return None


def generate_exercises(req: GrammarExerciseRequest) -> GrammarExerciseResponse:
    """Generate grammar exercises using LLM."""
    # Build context from the grammar point
    examples_text = ""
    for ex in req.examples[:5]:
        examples_text += f"  - {ex.target} → {ex.chinese}"
        if ex.pinyin:
            examples_text += f" ({ex.pinyin})"
        examples_text += "\n"

    user_prompt = f"""请为以下语法点生成练习题：

语法点：{req.title}
语言：{req.language}
结构模式：{req.pattern}
解释：{req.explanation}
例句：
{examples_text}"""

    llm = create_llm(temperature=0.7, max_tokens=1500)
    response = llm.invoke(
        [
            {"role": "system", "content": SYSTEM_PROMPT},
            {"role": "user", "content": user_prompt},
        ]
    )

    data = _extract_json(response.content)
    if not data or "exercises" not in data:
        raise ValueError("Failed to parse exercises from AI response")

    exercises = []
    for item in data["exercises"][:3]:
        exercises.append(
            Exercise(
                type=item.get("type", "fill_blank"),
                question=item.get("question", ""),
                options=item.get("options", []),
                answer=item.get("answer", ""),
                explanation=item.get("explanation", ""),
            )
        )

    return GrammarExerciseResponse(exercises=exercises)
