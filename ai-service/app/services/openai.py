import json
import os
from openai import OpenAI

from app.schemas.output import AIMessageOutput
from app.prompts.system import SYSTEM_PROMPT, SCENE_PROMPTS


def get_openai_client() -> OpenAI:
    """Get OpenAI client with optional base URL."""
    api_key = os.getenv("OPENAI_API_KEY")
    base_url = os.getenv("OPENAI_BASE_URL")
    return OpenAI(api_key=api_key, base_url=base_url)


def chat_with_ai(request: dict) -> AIMessageOutput:
    """Send message to OpenAI and get structured response."""
    client = get_openai_client()

    scene = request.get("scene", "daily")
    scene_prompt = SCENE_PROMPTS.get(scene, SCENE_PROMPTS["daily"])
    system_prompt = SYSTEM_PROMPT.format(scene_prompt=scene_prompt)

    messages = [{"role": "system", "content": system_prompt}]

    # Add history (last 10 messages)
    history = request.get("history", [])[-10:]
    for msg in history:
        role = msg.get("role", "user")
        content = msg.get("content", "")
        if role in ["user", "assistant"] and content:
            messages.append({"role": role, "content": content})

    # Add current user message
    messages.append({"role": "user", "content": request["message"]})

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