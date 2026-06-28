from fastapi import APIRouter, HTTPException

from app.schemas.course import (
    CourseGenerateRequest,
    CourseGenerateResponse,
)
from app.services.course import generate_course

router = APIRouter(prefix="/api", tags=["course"])


@router.post("/course/generate", response_model=CourseGenerateResponse)
async def generate_course_endpoint(request: CourseGenerateRequest):
    try:
        course = generate_course(
            topic=request.topic,
            level=request.level,
            lesson_count=request.lesson_count,
        )
        return CourseGenerateResponse(course=course)
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
