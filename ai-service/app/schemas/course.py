from pydantic import BaseModel, Field
from typing import Optional


class CourseGenerateRequest(BaseModel):
    topic: str = Field(min_length=1, max_length=200)
    level: str = Field(default="beginner", max_length=20)
    lesson_count: int = Field(default=5, ge=1, le=10)


class Lesson(BaseModel):
    title: str
    vietnamese: str
    chinese: str
    pronunciation: str
    grammar_note: str
    example_sentences: list[dict]
    practice_questions: list[str]


class Course(BaseModel):
    topic: str
    level: str
    lessons: list[Lesson]


class CourseGenerateResponse(BaseModel):
    course: Course
