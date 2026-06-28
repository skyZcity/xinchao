from typing import Optional

from langchain_openai import ChatOpenAI

from app.core.config import settings
from app.schemas.output import LLMConfig


def create_llm(
    config: Optional[LLMConfig] = None,
    temperature: float = 0.7,
    max_tokens: int = 500,
) -> ChatOpenAI:
    """Create a ChatOpenAI instance, merging request-level config with env defaults."""
    api_key = (config.api_key if config and config.api_key else settings.openai_api_key)
    base_url = (config.base_url if config and config.base_url else settings.openai_base_url) or None
    model = (config.model if config and config.model else settings.openai_model)

    kwargs: dict = {
        "model": model,
        "temperature": temperature,
        "max_tokens": max_tokens,
    }
    if api_key:
        kwargs["api_key"] = api_key
    if base_url:
        kwargs["base_url"] = base_url

    return ChatOpenAI(**kwargs)
