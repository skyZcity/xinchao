import json
from typing import Generator

from langchain_core.messages import HumanMessage, AIMessage
from langchain_core.output_parsers import StrOutputParser
from langchain_core.prompts import ChatPromptTemplate, MessagesPlaceholder

from app.core.llm import create_llm
from app.prompts.system import SYSTEM_PROMPT, SCENE_PROMPTS
from app.schemas.output import AIMessageOutput


def _build_system_prompt(request: dict) -> str:
    """Build the system prompt with scene, learning profile, and RAG context injected."""
    scene = request.get("scene", "daily")
    scene_prompt = SCENE_PROMPTS.get(scene, SCENE_PROMPTS["daily"])

    profile_section = ""
    lp = request.get("learning_profile")
    if lp and (lp.get("summary") or lp.get("weaknesses")):
        profile_section = (
            f"\n\n用户学习档案：\n"
            f"- 学习摘要：{lp.get('summary', '')}\n"
            f"- 擅长：{lp.get('strengths', '')}\n"
            f"- 薄弱点：{lp.get('weaknesses', '')}\n"
            "请根据用户的学习特征进行针对性教学。"
        )

    rag_section = ""
    rag_chunks = request.get("rag_context")
    if rag_chunks and len(rag_chunks) > 0:
        rag_section = "\n\n参考知识库内容（请在回答时参考以下内容，但不要直接提及知识库）：\n"
        for i, chunk in enumerate(rag_chunks, 1):
            rag_section += f"\n[参考{i}] {chunk.get('content', '')}\n"

    return SYSTEM_PROMPT.format(scene_prompt=scene_prompt, profile_section=profile_section, rag_section=rag_section)


def _build_prompt_template() -> ChatPromptTemplate:
    """Build the LCEL prompt template for the chat chain."""
    return ChatPromptTemplate.from_messages([
        ("system", "{system_prompt}"),
        MessagesPlaceholder(variable_name="history"),
        ("human", "{message}"),
    ])


def _prepare_chain_input(request: dict) -> dict:
    """Prepare the input dict for the LCEL chain."""
    system_prompt = _build_system_prompt(request)

    history_messages = []
    for msg in request.get("history", [])[-10:]:
        role = msg.get("role", "user")
        content = msg.get("content", "")
        if role == "user" and content:
            history_messages.append(HumanMessage(content=content))
        elif role == "assistant" and content:
            history_messages.append(AIMessage(content=content))

    return {
        "system_prompt": system_prompt,
        "history": history_messages,
        "message": request["message"],
    }


def chat_with_ai(request: dict) -> AIMessageOutput:
    """Non-streaming chat using LCEL chain with structured output."""
    llm = create_llm(config=request.get("llm_config"))
    structured_llm = llm.with_structured_output(AIMessageOutput)
    prompt = _build_prompt_template()

    chain = prompt | structured_llm
    chain_input = _prepare_chain_input(request)

    result = chain.invoke(chain_input)
    return result


def chat_stream_with_ai(request: dict) -> Generator:
    """Streaming chat using LCEL chain. Yields token strings, then final AIMessageOutput."""
    llm = create_llm(config=request.get("llm_config"))
    prompt = _build_prompt_template()

    chain = prompt | llm | StrOutputParser()
    chain_input = _prepare_chain_input(request)

    collected = []
    for chunk in chain.stream(chain_input):
        collected.append(chunk)
        yield chunk

    full_text = "".join(collected)
    try:
        data = json.loads(full_text)
        yield AIMessageOutput(**data)
    except json.JSONDecodeError:
        # The LLM may wrap its JSON in markdown fences or add trailing text.
        # Use a brace-counting extractor so nested objects (e.g. `correction`)
        # are captured — a flat regex like r'{[^{}]*}' cannot match nested braces.
        extracted = _extract_json(full_text)
        if extracted is not None:
            try:
                yield AIMessageOutput(**json.loads(extracted))
                return
            except (json.JSONDecodeError, ValueError):
                pass
        yield AIMessageOutput(
            vietnamese=full_text[:200] if full_text else "(no response)",
            chinese="",
            explanation="AI response could not be parsed as structured JSON",
            grammar="",
            next_question="请继续练习",
        )


def _extract_json(text: str) -> str | None:
    """Return the largest balanced-brace JSON substring, or None if absent.

    Scans for the first `{` and extends to the matching `}` by brace depth,
    tolerating braces inside quoted strings. Handles LLM output wrapped in
    markdown code fences or padded with explanatory prose.
    """
    i = text.find("{")
    if i == -1:
        return None
    depth = 0
    in_string = False
    escape = False
    for j, ch in enumerate(text[i:], i):
        if escape:
            escape = False
            continue
        if ch == "\\" and in_string:
            escape = True
            continue
        if ch == '"' :
            in_string = not in_string
            continue
        if in_string:
            continue
        if ch == "{":
            depth += 1
        elif ch == "}":
            depth -= 1
            if depth == 0:
                return text[i : j + 1]
    return None
