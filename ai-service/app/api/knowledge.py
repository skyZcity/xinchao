from fastapi import APIRouter, HTTPException, UploadFile, File, Form
from functools import partial
import logging

from starlette.concurrency import run_in_threadpool

from app.schemas.knowledge import (
    EmbeddingRequest,
    EmbeddingResponse,
)
from app.services.knowledge import (
    generate_embeddings,
    extract_text_from_pdf,
    extract_text_from_url,
)

logger = logging.getLogger("xinchao")

router = APIRouter(prefix="/api", tags=["knowledge"])


@router.post("/embeddings", response_model=EmbeddingResponse)
async def create_embeddings(request: EmbeddingRequest):
    try:
        # generate_embeddings is synchronous and calls the embedding API — run
        # it in a threadpool so it doesn't block the asyncio event loop.
        embeddings = await run_in_threadpool(
            partial(generate_embeddings, request.texts)
        )
        return EmbeddingResponse(embeddings=embeddings)
    except Exception as e:
        logger.exception("embedding generation failed")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/knowledge/parse-pdf")
async def parse_pdf(file: UploadFile = File(...)):
    """Extract text from an uploaded PDF file."""
    try:
        pdf_bytes = await file.read()
        # extract_text_from_pdf is synchronous (CPU-bound PDF parsing) — run it
        # in a threadpool so it doesn't block the asyncio event loop.
        text = await run_in_threadpool(partial(extract_text_from_pdf, pdf_bytes))
        return {"text": text, "length": len(text)}
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception as e:
        logger.exception("PDF parsing failed")
        raise HTTPException(status_code=500, detail="PDF parsing failed")


@router.post("/knowledge/parse-url")
async def parse_url(url: str = Form(...)):
    """Extract text content from a web page URL."""
    try:
        # extract_text_from_url is synchronous (blocks on HTTP fetch + parse) —
        # run it in a threadpool so it doesn't block the asyncio event loop.
        text = await run_in_threadpool(partial(extract_text_from_url, url))
        return {"text": text, "length": len(text)}
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception as e:
        logger.exception("URL parsing failed")
        raise HTTPException(status_code=500, detail="URL parsing failed")
