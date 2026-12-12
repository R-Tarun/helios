import asyncio
import copy
from typing import Any

import boto3


class BedrockConverseClient:
    def __init__(self, model_id: str, region_name: str) -> None:
        self.model_id = model_id
        self._client = boto3.client("bedrock-runtime", region_name=region_name)

    def build_tool_config(
        self, mcp_tools: list[Any], cluster_ids: list[str]
    ) -> dict[str, Any]:
        tools: list[dict[str, Any]] = []
        for tool in mcp_tools:
            schema = copy.deepcopy(tool.inputSchema or {"type": "object", "properties": {}})
            props = schema.setdefault("properties", {})
            props["cluster_id"] = {
                "type": "string",
                "enum": cluster_ids,
                "description": "Target Kubernetes cluster ID.",
            }
            required = list(schema.get("required", []))
            if "cluster_id" not in required:
                required.append("cluster_id")
            schema["required"] = required

            tools.append(
                {
                    "toolSpec": {
                        "name": tool.name,
                        "description": tool.description or f"MCP tool {tool.name}",
                        "inputSchema": {"json": schema},
                    }
                }
            )
        return {"tools": tools}

    async def converse(
        self,
        messages: list[dict[str, Any]],
        system_prompt: str,
        tool_config: dict[str, Any] | None = None,
    ) -> dict[str, Any]:
        kwargs: dict[str, Any] = {
            "modelId": self.model_id,
            "messages": messages,
            "system": [{"text": system_prompt}],
        }
        if tool_config and tool_config.get("tools"):
            kwargs["toolConfig"] = tool_config
        return await asyncio.to_thread(self._client.converse, **kwargs)