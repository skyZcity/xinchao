from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    """Centralized configuration from environment variables."""

    openai_api_key: str = ""
    openai_base_url: str = ""
    openai_model: str = "gpt-4o-mini"

    model_config = {"env_prefix": "OPENAI_"}


settings = Settings()
