"""LangGraph workflow for the chat pipeline.

Orchestrates: build_context → invoke_llm → handle_response
"""

from typing import Any, Optional, TypedDict

from langgraph.graph import END, START, StateGraph

from app.core.llm import create_llm
from app.schemas.output import AIMessageOutput
from app.services.openai import _build_prompt_template, _prepare_chain_input


# --- State schema ---


class ChatState(TypedDict):
    request: dict
    chain_input: dict
    response: Optional[AIMessageOutput]
    has_correction: bool
    error: Optional[str]


# --- Nodes ---


def build_context(state: ChatState) -> dict:
    """Build the system prompt and format history into chain input."""
    return {"chain_input": _prepare_chain_input(state["request"])}


def invoke_llm(state: ChatState) -> dict:
    """Call the LCEL chain with structured output."""
    llm = create_llm(config=state["request"].get("llm_config"))
    structured_llm = llm.with_structured_output(AIMessageOutput)
    chain = _build_prompt_template() | structured_llm
    return {"response": chain.invoke(state["chain_input"])}


def handle_response(state: ChatState) -> dict:
    """Check for corrections in the response."""
    response = state["response"]
    has_correction = response.correction is not None if response else False
    return {"has_correction": has_correction}


# --- Graph definition ---


def _build_graph() -> Any:
    """Build and compile the LangGraph state graph."""
    graph = StateGraph(ChatState)

    graph.add_node("build_context", build_context)
    graph.add_node("invoke_llm", invoke_llm)
    graph.add_node("handle_response", handle_response)

    graph.add_edge(START, "build_context")
    graph.add_edge("build_context", "invoke_llm")
    graph.add_edge("invoke_llm", "handle_response")
    graph.add_edge("handle_response", END)

    return graph.compile()


chat_workflow = _build_graph()


def run_chat_workflow(request: dict) -> AIMessageOutput:
    """Run the full chat workflow and return the AI response."""
    initial_state: ChatState = {
        "request": request,
        "chain_input": {},
        "response": None,
        "has_correction": False,
        "error": None,
    }

    result = chat_workflow.invoke(initial_state)
    return result["response"]
