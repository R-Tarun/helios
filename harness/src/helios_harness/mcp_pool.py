from contextlib import AsyncExitStack
from typing import Any

from mcp import ClientSession
from mcp.client.streamable_http import streamablehttp_client

from helios_harness.config import ClusterConfig
from helios_harness.schemas import ToolInfo


class MultiClusterMCPPool:
    def __init__(self, clusters: list[ClusterConfig]) -> None:
        self._clusters = {c.cluster_id: c for c in clusters}
        self._stack = AsyncExitStack()
        self._sessions: dict[str, ClientSession] = {}
        self._tools_by_cluster: dict[str, list[Any]] = {}

    async def start(self) -> None:
        for cluster_id, cfg in self._clusters.items():
            headers = {"Authorization": f"Bearer {cfg.bearer_token}"} if cfg.bearer_token else None
            read_stream, write_stream, _ = await self._stack.enter_async_context(
                streamablehttp_client(cfg.url, headers=headers)
            )
            session = await self._stack.enter_async_context(
                ClientSession(read_stream, write_stream)
            )
            await session.initialize()
            self._sessions[cluster_id] = session

            tools_resp = await session.list_tools()
            self._tools_by_cluster[cluster_id] = tools_resp.tools

    async def close(self) -> None:
        await self._stack.aclose()

    @property
    def cluster_ids(self) -> list[str]:
        return list(self._sessions.keys())

    def canonical_tools(self) -> list[Any]:
        seen: dict[str, Any] = {}
        for tools in self._tools_by_cluster.values():
            for tool in tools:
                seen.setdefault(tool.name, tool)
        return list(seen.values())

    def list_tool_info(self) -> list[ToolInfo]:
        tool_clusters: dict[str, list[str]] = {}
        tool_descs: dict[str, str | None] = {}
        for cluster_id, tools in self._tools_by_cluster.items():
            for tool in tools:
                tool_clusters.setdefault(tool.name, []).append(cluster_id)
                tool_descs.setdefault(tool.name, tool.description)

        return [
            ToolInfo(name=name, description=tool_descs[name], clusters=clusters)
            for name, clusters in sorted(tool_clusters.items())
        ]

    async def call_tool(
        self, cluster_id: str, tool_name: str, arguments: dict[str, Any]
    ) -> tuple[str, bool]:
        session = self._sessions.get(cluster_id)
        if session is None:
            return f"Unknown cluster_id '{cluster_id}'. Available: {self.cluster_ids}", True

        result = await session.call_tool(tool_name, arguments=arguments)
        parts = [
            item.text if getattr(item, "type", None) == "text" else str(item)
            for item in result.content
        ]
        text = "\n".join(parts) if parts else "(empty tool output)"
        return text, bool(result.isError)