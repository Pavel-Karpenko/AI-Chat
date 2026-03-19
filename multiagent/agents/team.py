import json
from typing import AsyncIterator, Any
from autogen_agentchat.agents import AssistantAgent
from autogen_agentchat.teams import RoundRobinGroupChat
from autogen_agentchat.conditions import TextMentionTermination
from autogen_ext.models.ollama import OllamaChatCompletionClient
from autogen_core.models import ModelInfo
from .config import DEFAULT_AGENTS


async def run_team(
    message: str,
    model: str,
    ollama_url: str,
    agent_configs: list[dict] | None = None,
) -> AsyncIterator[dict[str, Any]]:
    configs = agent_configs or DEFAULT_AGENTS

    client = OllamaChatCompletionClient(
        model=model,
        host=ollama_url,
        model_info=ModelInfo(
            vision=False,
            function_calling=False,
            json_output=False,
            family="unknown",
        ),
    )

    agents = [
        AssistantAgent(
            name=cfg["name"],
            model_client=client,
            system_message=cfg["system_message"],
        )
        for cfg in configs
    ]

    termination = TextMentionTermination("TERMINATE")
    team = RoundRobinGroupChat(agents, termination_condition=termination)

    async for event in team.run_stream(task=message):
        # AgentEvent or TaskResult
        name = getattr(event, "source", None) or ""
        content = ""
        done = True

        if hasattr(event, "content"):
            content = str(event.content)
        elif hasattr(event, "messages"):
            # TaskResult — final summary
            yield {"agent_name": "", "delta": "", "done": True, "finished": True}
            return

        if content:
            yield {"agent_name": name, "delta": content, "done": done}

    yield {"agent_name": "", "delta": "", "done": True, "finished": True}
