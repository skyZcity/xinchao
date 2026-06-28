from langchain_core.prompts import ChatPromptTemplate

from app.core.llm import create_llm
from app.schemas.output import LearningProfile


MEMORY_SYSTEM_PROMPT = """你是一个学习分析助手。根据用户的学习对话历史，分析用户的学习模式。

请输出严格的JSON格式：
{{
  "summary": "学习摘要，描述用户的学习进度和特点",
  "strengths": "用户擅长的方面",
  "weaknesses": "用户需要改进的地方，如常犯的语法错误、发音问题等"
}}

要求：
1. 摘要简洁，不超过 200 字
2. 重点标注用户的薄弱环节，帮助后续教学针对性改进
3. strengths 和 weaknesses 各不超过 100 字
"""


def _build_memory_prompt() -> ChatPromptTemplate:
    """Build the LCEL prompt template for memory summary generation."""
    return ChatPromptTemplate.from_messages([
        ("system", MEMORY_SYSTEM_PROMPT),
        ("human", "{context}"),
    ])


def generate_summary(history_messages: list[dict], existing_summary: str = "") -> dict:
    """Generate a learning profile summary using LCEL chain with structured output."""
    llm = create_llm(temperature=0.3, max_tokens=300)
    structured_llm = llm.with_structured_output(LearningProfile)
    prompt = _build_memory_prompt()

    chain = prompt | structured_llm

    context = ""
    if existing_summary:
        context += f"现有学习摘要：{existing_summary}\n\n"

    context += "最近的对话记录：\n"
    for msg in history_messages[-50:]:
        role = msg.get("role", "user")
        content = msg.get("content", "")
        if role in ["user", "assistant"] and content:
            context += f"{role}: {content}\n"

    result = chain.invoke({"context": context})

    return {
        "summary": result.summary,
        "strengths": result.strengths,
        "weaknesses": result.weaknesses,
    }
