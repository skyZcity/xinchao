from functools import lru_cache
from typing import Optional

from langchain_openai import ChatOpenAI

from app.core.config import settings
from app.schemas.output import LLMConfig

# Hard cap on distinct LLM instances kept in memory. Distinct combos come from
# the (model, base_url, api_key) tuple plus the per-task temperature/max_tokens,
# so even with several tasks this stays small.
_MAX_LLM_CACHE = 32

# Request timeout (seconds) for LLM API calls. Prevents hanging requests from
# blocking the worker indefinitely when the upstream provider is slow or down.
_LLM_TIMEOUT = 120.0


def _effective(value: str, fallback: str) -> str:
    """Return the request override if set, otherwise the env default."""
    return value if value else fallback


@lru_cache(maxsize=_MAX_LLM_CACHE)
def _new_chat_openai(
    model: str,
    base_url: str,
    api_key: str,
    temperature: float,
    max_tokens: int,
) -> ChatOpenAI:
    """Create a ChatOpenAI instance for the given resolved config.

    Results are cached by the hashable (model, base_url, api_key, temperature,
    max_tokens) tuple so repeated requests sharing the same config reuse the
    same underlying HTTP client and connection pool instead of reconstructing
    one per call.
    """
    kwargs: dict = {
        "model": model,
        "temperature": temperature,
        "max_tokens": max_tokens,
        # Retry transient failures (rate limits, timeouts, 5xx) with exponential
        # backoff so a brief provider hiccup doesn't surface as a 500 to the
        # user. langchain retries the non-streaming invoke path; streaming uses
        # the underlying OpenAI client's own retry configuration.
        "max_retries": 3,
        # Hard timeout so a stalled provider doesn't hold the worker forever.
        "timeout": _LLM_TIMEOUT,
    }
    if api_key:
        kwargs["api_key"] = api_key
    if base_url:
        kwargs["base_url"] = base_url
    return ChatOpenAI(**kwargs)


def create_llm(
    config: Optional[LLMConfig] = None,
    temperature: float = 0.7,
    max_tokens: int = 500,
) -> ChatOpenAI:
    """Return a cached ChatOpenAI instance merged with env defaults.

    Identical configs hit the LRU cache and share the same client; a user
    overriding their LLM settings gets a separate cached instance for that
    specific combination.
    """
    c = config or LLMConfig()
    model = _effective(c.model, settings.openai_model)
    base_url = _effective(c.base_url, settings.openai_base_url)
    api_key = _effective(c.api_key, settings.openai_api_key)
    return _new_chat_openai(
        model=model,
        base_url=base_url,
        api_key=api_key,
        temperature=temperature,
        max_tokens=max_tokens,
    )


def clear_llm_cache() -> None:
    """Invalidate the LLM instance cache. Useful after config reloads."""
    _new_chat_openai.cache_clear()
