"""Knowledge base service for embeddings, RAG retrieval, PDF parsing, and web scraping."""

import io
import ipaddress
import re
from functools import lru_cache
from urllib.parse import urlparse

import requests
from bs4 import BeautifulSoup
from langchain_openai import OpenAIEmbeddings
from pypdf import PdfReader

from app.core.config import settings

MAX_PDF_SIZE = 10 * 1024 * 1024  # 10MB
MAX_URL_RESPONSE_SIZE = 5 * 1024 * 1024  # 5MB
MAX_PDF_PAGES = 200

# Cached embedding client — constructing OpenAIEmbeddings on every call wastes
# a fresh HTTP session per batch. The config is process-wide and static, so a
# single cached instance is safe.
_EMBEDDING_CACHE_MAX = 4

# Request timeout (seconds) for embedding API calls.
_EMBEDDING_TIMEOUT = 60.0


@lru_cache(maxsize=_EMBEDDING_CACHE_MAX)
def _new_embedding(api_key: str, base_url: str) -> OpenAIEmbeddings:
    kwargs: dict = {}
    if api_key:
        kwargs["openai_api_key"] = api_key
    if base_url:
        # `base_url` is the current parameter name; `openai_api_base` is
        # deprecated in recent langchain-openai and may be removed.
        kwargs["base_url"] = base_url
    # Retry transient failures (rate limits, timeouts, 5xx) with exponential
    # backoff so a brief provider hiccup doesn't surface as a 500.
    kwargs["max_retries"] = 3
    # Hard timeout so a stalled provider doesn't hold the worker forever.
    kwargs["timeout"] = _EMBEDDING_TIMEOUT
    return OpenAIEmbeddings(**kwargs)


def get_embedding_model() -> OpenAIEmbeddings:
    """Get a cached OpenAIEmbeddings instance, keyed by resolved config."""
    return _new_embedding(
        api_key=settings.openai_api_key or "",
        base_url=settings.openai_base_url or "",
    )


def generate_embeddings(texts: list[str]) -> list[list[float]]:
    """Generate embeddings for a list of texts."""
    model = get_embedding_model()
    return model.embed_documents(texts)


def _validate_url(url: str) -> None:
    """Validate URL to prevent SSRF attacks."""
    parsed = urlparse(url)
    if parsed.scheme not in ("http", "https"):
        raise ValueError(f"Unsupported URL scheme: {parsed.scheme}")

    hostname = parsed.hostname
    if not hostname:
        raise ValueError("URL has no hostname")

    try:
        ip = ipaddress.ip_address(hostname)
        if ip.is_private or ip.is_loopback or ip.is_link_local:
            raise ValueError(f"Access to private IP addresses is not allowed: {hostname}")
    except ValueError as e:
        if "not allowed" in str(e):
            raise
        pass


def extract_text_from_pdf(pdf_bytes: bytes) -> str:
    """Extract text content from PDF bytes."""
    if len(pdf_bytes) > MAX_PDF_SIZE:
        raise ValueError(f"PDF file too large (max {MAX_PDF_SIZE // 1024 // 1024}MB)")

    reader = PdfReader(io.BytesIO(pdf_bytes))
    pages_text = []
    for i, page in enumerate(reader.pages):
        if i >= MAX_PDF_PAGES:
            break
        text = page.extract_text()
        if text and text.strip():
            pages_text.append(text.strip())
    return "\n\n".join(pages_text)


def extract_text_from_url(url: str) -> str:
    """Extract main text content from a web page URL with SSRF protection.

    The response body is streamed in chunks and the size limit is enforced
    during download so a malicious server cannot force us to buffer an
    arbitrarily large payload before we notice (Content-Length is optional and
    easily spoofed).
    """
    _validate_url(url)

    headers = {
        "User-Agent": "Mozilla/5.0 (compatible; XinChaoBot/1.0)"
    }
    resp = requests.get(url, headers=headers, timeout=30, allow_redirects=False, stream=True)

    # Follow a single redirect manually. The initial request already has
    # allow_redirects=False so we stay in control of what we fetch.
    if resp.status_code in (301, 302, 303, 307, 308):
        location = resp.headers.get("Location", "")
        if not location:
            raise ValueError("Redirect without Location header")
        _validate_url(location)
        resp.close()
        resp = requests.get(location, headers=headers, timeout=30, allow_redirects=False, stream=True)

    resp.raise_for_status()

    # Stream the body and enforce the size cap while reading so we never hold
    # more than MAX_URL_RESPONSE_SIZE bytes in memory. A bytearray grows in
    # place (amortized O(1) per append) instead of allocating a list of chunks
    # plus a final b"".join(...) copy.
    body = bytearray()
    total = 0
    for chunk in resp.iter_content(chunk_size=8192):
        total += len(chunk)
        if total > MAX_URL_RESPONSE_SIZE:
            resp.close()
            raise ValueError(f"Response too large (max {MAX_URL_RESPONSE_SIZE // 1024 // 1024}MB)")
        body.extend(chunk)

    resp_encoding = resp.encoding if hasattr(resp, "encoding") else None
    resp.encoding = resp.apparent_encoding
    soup = BeautifulSoup(bytes(body).decode(resp_encoding or "utf-8", errors="replace"), "html.parser")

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
