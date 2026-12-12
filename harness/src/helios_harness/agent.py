from typing import Any

from helios_harness.bedrock_llm import BedrockConverseClient
from helios_harness.mcp_pool import MultiClusterMCPPool
from helios_harness.schemas import ToolCallTrace

SYSTEM_PROMPT = (
    "You are Helios, a Kubernetes operations assistant. "
    "Always include cluster_id when calling cluster tools. "
    "Be concise and report exact cluster names, namespaces, and resource states."
)


async def run_agent_turn(
    prompt: str,
    messages: list[dict[str, Any]],
    llm: BedrockConverseClient,
    mcp_pool: MultiClusterMCPPool,
    max_steps: int = 8,
) -> tuple[str, list[dict[str, Any]], list[ToolCallTrace]]:
    working_messages = [*messages, {"role": "user", "content": [{"text": prompt}]}]
    tool_config = llm.build_tool_config(
        mcp_tools=mcp_pool.canonical_tools(),
        cluster_ids=mcp_pool.cluster_ids,
    )
    traces: list[ToolCallTrace] = []

    for _ in range(max_steps):
        response = await llm.converse(
            messages=working_messages,
            system_prompt=SYSTEM_PROMPT,
            tool_config=tool_config,
        )
        assistant_msg = response["output"]["message"]
        working_messages.append(assistant_msg)

        content_blocks = assistant_msg.get("content", [])
        if response.get("stopReason") != "tool_use":
            reply = "\n".join(b["text"] for b in content_blocks if "text" in b).strip()
            return reply, working_messages, traces

        tool_results: list[dict[str, Any]] = []
        for block in content_blocks:
            if "toolUse" not in block:
                continue
            tool_use = block["toolUse"]
            args = dict(tool_use.get("input") or {})
            cluster_id = str(args.pop("cluster_id", ""))
            tool_name = tool_use["name"]

            output_text, is_error = await mcp_pool.call_tool(
                cluster_id=cluster_id,
                tool_name=tool_name,
                arguments=args,
            )
            traces.append(
                ToolCallTrace(
                    cluster_id=cluster_id,
                    tool_name=tool_name,
                    arguments=args,
                    is_error=is_error,
                    output_preview=output_text[:300],
                )
            )

            result_block: dict[str, Any] = {
                "toolUseId": tool_use["toolUseId"],
                "content": [{"text": output_text}],
            }
            if is_error:
                result_block["status"] = "error"
            tool_results.append({"toolResult": result_block})

        working_messages.append({"role": "user", "content": tool_results})

    return "Reached maximum tool iterations before completing response.", working_messages, traces