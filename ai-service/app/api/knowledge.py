from fastapi import APIRouter, HTTPException, UploadFile, File, Form

from app.schemas.knowledge import (
    EmbeddingRequest,
    EmbeddingResponse,
)
from app.services.knowledge import (
    generate_embeddings,
    extract_text_from_pdf,
    extract_text_from_url,
)

router = APIRouter(prefix="/api", tags=["knowledge"])


@router.post("/embeddings", response_model=EmbeddingResponse)
async def create_embeddings(request: EmbeddingRequest):
    try:
        embeddings = generate_embeddings(request.texts)
        return EmbeddingResponse(embeddings=embeddings)
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/knowledge/parse-pdf")
async def parse_pdf(file: UploadFile = File(...)):
    """Extract text from an uploaded PDF file."""
    try:
        pdf_bytes = await file.read()
        text = extract_text_from_pdf(pdf_bytes)
        return {"text": text, "length": len(text)}
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception:
        raise HTTPException(status_code=500, detail="PDF parsing failed")


@router.post("/knowledge/parse-url")
async def parse_url(url: str = Form(...)):
    """Extract text content from a web page URL."""
    try:
        text = extract_text_from_url(url)
        return {"text": text, "length": len(text)}
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception:
        raise HTTPException(status_code=500, detail="URL parsing failed")
