from fastapi import APIRouter, HTTPException

from app.schemas.grammar_exercise import (
    GrammarExerciseRequest,
    GrammarExerciseResponse,
)
from app.services.grammar_exercise import generate_exercises

router = APIRouter(prefix="/api", tags=["grammar"])


@router.post("/grammar/exercises", response_model=GrammarExerciseResponse)
async def grammar_exercises_endpoint(request: GrammarExerciseRequest):
    try:
        return generate_exercises(request)
    except ValueError as e:
        raise HTTPException(status_code=422, detail=str(e))
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
