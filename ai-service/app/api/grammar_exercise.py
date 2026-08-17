from fastapi import APIRouter, HTTPException
from functools import partial
import logging

from starlette.concurrency import run_in_threadpool

from app.schemas.grammar_exercise import (
    GrammarExerciseRequest,
    GrammarExerciseResponse,
)
from app.services.grammar_exercise import generate_exercises

logger = logging.getLogger("xinchao")

router = APIRouter(prefix="/api", tags=["grammar"])


@router.post("/grammar/exercises", response_model=GrammarExerciseResponse)
async def grammar_exercises_endpoint(request: GrammarExerciseRequest):
    try:
        # generate_exercises is synchronous and calls the LLM — run it in a
        # threadpool so it doesn't block the asyncio event loop while waiting.
        result = await run_in_threadpool(partial(generate_exercises, request))
        return result
    except ValueError as e:
        raise HTTPException(status_code=422, detail=str(e))
    except Exception as e:
        logger.exception("grammar exercise generation failed")
        raise HTTPException(status_code=500, detail=str(e))
