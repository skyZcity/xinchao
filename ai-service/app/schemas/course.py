from pydantic import BaseModel
from typing import Optional


class CourseGenerateRequest(BaseModel):
    topic: str
    level: str = "beginner"
    lesson_count: int = 5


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
