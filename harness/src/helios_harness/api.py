from collections.abc import AsyncIterator
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request
import uvicorn

from helios_harness.agent import run_agent_turn
from helios_harness.bedrock_llm import BedrockConverseClient
from helios_harness.config import settings
from helios_harness.mcp_pool import MultiClusterMCPPool
from helios_harness.schemas import ChatRequest, ChatResponse, HealthResponse, ToolInfo


@asynccontextmanager
async def lifespan(app: FastAPI) -> AsyncIterator[None]:
    pool = MultiClusterMCPPool(settings.clusters)
    await pool.start()
    llm = BedrockConverseClient(
        model_id=settings.bedrock_model_id,
        region_name=settings.aws_region,
    )
    app.state.mcp_pool = pool
    app.state.llm = llm
    try:
        yield
    finally:
        await pool.close()


app = FastAPI(title="Helios Harness API", version="0.1.0", lifespan=lifespan)


@app.get("/health", response_model=HealthResponse)
async def health(request: Request) -> HealthResponse:
    pool: MultiClusterMCPPool = request.app.state.mcp_pool
    return HealthResponse(status="ok", clusters=pool.cluster_ids)


@app.get("/clusters", response_model=list[str])
async def list_clusters(request: Request) -> list[str]:
    pool: MultiClusterMCPPool = request.app.state.mcp_pool
    return pool.cluster_ids


@app.get("/tools", response_model=list[ToolInfo])
async def list_tools(request: Request) -> list[ToolInfo]:
    pool: MultiClusterMCPPool = request.app.state.mcp_pool
    return pool.list_tool_info()


@app.post("/chat", response_model=ChatResponse)
async def chat(payload: ChatRequest, request: Request) -> ChatResponse:
    pool: MultiClusterMCPPool = request.app.state.mcp_pool
    llm: BedrockConverseClient = request.app.state.llm
    reply, updated_messages, traces = await run_agent_turn(
        prompt=payload.prompt,
        messages=payload.messages,
        llm=llm,
        mcp_pool=pool,
        max_steps=payload.max_steps or settings.max_tool_steps,
    )
    return ChatResponse(reply=reply, messages=updated_messages, tool_calls=traces)


def run() -> None:
    uvicorn.run(
        "helios_harness.api:app",
        host=settings.host,
        port=settings.port,
        reload=False,
    )