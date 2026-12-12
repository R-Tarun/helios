from typing import Any
from pydantic import BaseModel, Field


class HealthResponse(BaseModel):
    status: str = "ok"
    clusters: list[str]


class ToolInfo(BaseModel):
    name: str
    description: str | None = None
    clusters: list[str] = Field(default_factory=list)


class ToolCallTrace(BaseModel):
    cluster_id: str
    tool_name: str
    arguments: dict[str, Any]
    is_error: bool = False
    output_preview: str = ""


class ChatRequest(BaseModel):
    prompt: str = Field(..., min_length=1)
    messages: list[dict[str, Any]] = Field(default_factory=list)
    max_steps: int | None = Field(default=None, ge=1, le=20)


class ChatResponse(BaseModel):
    reply: str
    messages: list[dict[str, Any]]
    tool_calls: list[ToolCallTrace] = Field(default_factory=list)