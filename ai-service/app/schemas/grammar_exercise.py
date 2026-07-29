from pydantic import BaseModel, Field


class GrammarExample(BaseModel):
    target: str
    chinese: str
    pinyin: str = ""


class GrammarExerciseRequest(BaseModel):
    grammar_id: str = Field(min_length=1, max_length=100)
    language: str = Field(pattern="^(vi|ja|en)$")
    title: str = Field(max_length=200)
    pattern: str = Field(default="", max_length=500)
    explanation: str = Field(default="", max_length=2000)
    examples: list[GrammarExample] = Field(default_factory=list)


class Exercise(BaseModel):
    type: str = Field(pattern="^(fill_blank|sentence_build|error_correction)$")
    question: str
    options: list[str] = Field(default_factory=list)
    answer: str
    explanation: str


class GrammarExerciseResponse(BaseModel):
    exercises: list[Exercise]
