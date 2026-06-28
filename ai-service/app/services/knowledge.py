"""Knowledge base service for embeddings, RAG retrieval, PDF parsing, and web scraping."""

import io
import re

import requests
from bs4 import BeautifulSoup
from langchain_openai import OpenAIEmbeddings
from pypdf import PdfReader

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


def extract_text_from_pdf(pdf_bytes: bytes) -> str:
    """Extract text content from PDF bytes."""
    reader = PdfReader(io.BytesIO(pdf_bytes))
    pages_text = []
    for page in reader.pages:
        text = page.extract_text()
        if text and text.strip():
            pages_text.append(text.strip())
    return "\n\n".join(pages_text)


def extract_text_from_url(url: str) -> str:
    """Extract main text content from a web page URL."""
    headers = {
        "User-Agent": "Mozilla/5.0 (compatible; XinChaoBot/1.0)"
    }
    resp = requests.get(url, headers=headers, timeout=30)
    resp.raise_for_status()
    resp.encoding = resp.apparent_encoding

    soup = BeautifulSoup(resp.text, "html.parser")

    for tag in soup(["script", "style", "nav", "footer", "header", "aside", "form"]):
        tag.decompose()

    main = soup.find("main") or soup.find("article") or soup.find("body")
    if main:
        text = main.get_text(separator="\n", strip=True)
    else:
        text = soup.get_text(separator="\n", strip=True)

    lines = [line.strip() for line in text.split("\n") if line.strip()]
    text = "\n".join(lines)
    text = re.sub(r"\n{3,}", "\n\n", text)

    return text
