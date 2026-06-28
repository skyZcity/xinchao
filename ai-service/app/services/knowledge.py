"""Knowledge base service for embeddings and RAG retrieval."""

from langchain_openai import OpenAIEmbeddings

from app.core.config import settings


def get_embedding_model() -> OpenAIEmbeddings:
    """Get the embedding model instance."""
    kwargs: dict = {}
    if settings.openai_api_key:
        kwargs["openai_api_key"] = settings.openai_api_key
    if settings.openai_base_url:
        kwargs["openai_api_base"] = settings.openai_base_url
    return OpenAIEmbeddings(**kwargs)


def generate_embeddings(texts: list[str]) -> list[list[float]]:
    """Generate embeddings for a list of texts."""
    model = get_embedding_model()
    return model.embed_documents(texts)
