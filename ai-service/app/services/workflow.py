"""LangGraph workflow for the chat pipeline.

Orchestrates: build_context → invoke_llm → handle_response
"""

from typing import Any, Optional, TypedDict

from langchain_core.messages import AIMessage, HumanMessage
from langchain_core.prompts import ChatPromptTemplate, MessagesPlaceholder
from langgraph.graph import END, START, StateGraph

from app.core.llm import create_llm
from app.schemas.output import AIMessageOutput
from app.services.openai import _build_system_prompt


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
    request = state["request"]
    system_prompt = _build_system_prompt(request)

    history_messages = []
    for msg in request.get("history", [])[-10:]:
        role = msg.get("role", "user")
        content = msg.get("content", "")
        if role == "user" and content:
            history_messages.append(HumanMessage(content=content))
        elif role == "assistant" and content:
            history_messages.append(AIMessage(content=content))

    chain_input = {
        "system_prompt": system_prompt,
        "history": history_messages,
        "message": request["message"],
    }
    return {"chain_input": chain_input}


def invoke_llm(state: ChatState) -> dict:
    """Call the LCEL chain with structured output."""
    request = state["request"]
    chain_input = state["chain_input"]

    llm = create_llm(config=request.get("llm_config"))
    structured_llm = llm.with_structured_output(AIMessageOutput)
    prompt = ChatPromptTemplate.from_messages([
        ("system", "{system_prompt}"),
        MessagesPlaceholder(variable_name="history"),
        ("human", "{message}"),
    ])

    chain = prompt | structured_llm
    response = chain.invoke(chain_input)
    return {"response": response}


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
