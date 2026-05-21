import json
import os
from openai import OpenAI


MEMORY_SYSTEM_PROMPT = """你是一个学习分析助手。根据用户的学习对话历史，分析用户的学习模式。

请输出严格的JSON格式：
{
  "summary": "学习摘要，描述用户的学习进度和特点",
  "strengths": "用户擅长的方面",
  "weaknesses": "用户需要改进的地方，如常犯的语法错误、发音问题等"
}

要求：
1. 摘要简洁，不超过 200 字
2. 重点标注用户的薄弱环节，帮助后续教学针对性改进
3. strengths 和 weaknesses 各不超过 100 字
"""


def get_openai_client() -> OpenAI:
    api_key = os.getenv("OPENAI_API_KEY")
    base_url = os.getenv("OPENAI_BASE_URL")
    return OpenAI(api_key=api_key, base_url=base_url)


def generate_summary(history_messages: list[dict], existing_summary: str = "") -> dict:
    client = get_openai_client()

    messages = [{"role": "system", "content": MEMORY_SYSTEM_PROMPT}]

    context = ""
    if existing_summary:
        context += f"现有学习摘要：{existing_summary}\n\n"

    context += "最近的对话记录：\n"
    for msg in history_messages[-50:]:
        role = msg.get("role", "user")
        content = msg.get("content", "")
        if role in ["user", "assistant"] and content:
            context += f"{role}: {content}\n"

    messages.append({"role": "user", "content": context})

    completion = client.chat.completions.create(
        model="gpt-4o-mini",
        messages=messages,
        response_format={"type": "json_object"},
        temperature=0.3,
        max_tokens=300,
    )

    content = completion.choices[0].message.content
    data = json.loads(content)

    return {
        "summary": data.get("summary", ""),
        "strengths": data.get("strengths", ""),
        "weaknesses": data.get("weaknesses", ""),
    }
