import json
import os
from openai import OpenAI

from app.schemas.output import AIMessageOutput
from app.prompts.system import SYSTEM_PROMPT, SCENE_PROMPTS


def get_openai_client() -> OpenAI:
    api_key = os.getenv("OPENAI_API_KEY")
    base_url = os.getenv("OPENAI_BASE_URL")
    return OpenAI(api_key=api_key, base_url=base_url)


def _build_messages(request: dict) -> list[dict]:
    scene = request.get("scene", "daily")
    scene_prompt = SCENE_PROMPTS.get(scene, SCENE_PROMPTS["daily"])

    profile_section = ""
    lp = request.get("learning_profile")
    if lp and (lp.get("summary") or lp.get("weaknesses")):
        profile_section = (
            f"\n\n用户学习档案：\n"
            f"- 学习摘要：{lp.get('summary', '')}\n"
            f"- 擅长：{lp.get('strengths', '')}\n"
            f"- 薄弱点：{lp.get('weaknesses', '')}\n"
            "请根据用户的学习特征进行针对性教学。"
        )

    system_prompt = SYSTEM_PROMPT.format(scene_prompt=scene_prompt, profile_section=profile_section)

    messages = [{"role": "system", "content": system_prompt}]

    history = request.get("history", [])[-10:]
    for msg in history:
        role = msg.get("role", "user")
        content = msg.get("content", "")
        if role in ["user", "assistant"] and content:
            messages.append({"role": role, "content": content})

    messages.append({"role": "user", "content": request["message"]})
    return messages


def chat_with_ai(request: dict) -> AIMessageOutput:
    client = get_openai_client()
    messages = _build_messages(request)

    completion = client.chat.completions.create(
        model="gpt-4o-mini",
        messages=messages,
        response_format={"type": "json_object"},
        temperature=0.7,
        max_tokens=500,
    )

    content = completion.choices[0].message.content
    data = json.loads(content)
    return AIMessageOutput(**data)


def chat_stream_with_ai(request: dict):
    client = get_openai_client()
    messages = _build_messages(request)

    stream = client.chat.completions.create(
        model="gpt-4o-mini",
        messages=messages,
        response_format={"type": "json_object"},
        temperature=0.7,
        max_tokens=500,
        stream=True,
    )

    collected = []
    for chunk in stream:
        delta = chunk.choices[0].delta
        if delta.content:
            collected.append(delta.content)
            yield delta.content

    full_text = "".join(collected)
    try:
        data = json.loads(full_text)
        yield AIMessageOutput(**data)
    except json.JSONDecodeError:
        yield None
