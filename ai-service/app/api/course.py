from fastapi import APIRouter, HTTPException
from functools import partial
import logging

from starlette.concurrency import run_in_threadpool

from app.schemas.course import (
    CourseGenerateRequest,
    CourseGenerateResponse,
)
from app.services.course import generate_course

logger = logging.getLogger("xinchao")

router = APIRouter(prefix="/api", tags=["course"])


@router.post("/course/generate", response_model=CourseGenerateResponse)
async def generate_course_endpoint(request: CourseGenerateRequest):
    try:
        # generate_course is synchronous and calls the LLM — run it in a
        # threadpool so it doesn't block the asyncio event loop while waiting.
        course = await run_in_threadpool(
            partial(
                generate_course,
                topic=request.topic,
                level=request.level,
                lesson_count=request.lesson_count,
            )
        )
        return CourseGenerateResponse(course=course)
    except Exception as e:
        logger.exception("course generation failed")
        raise HTTPException(status_code=500, detail=str(e))
