import json
import os
from fastapi import FastAPI
from fastapi.responses import StreamingResponse
from pydantic import BaseModel
from agents.team import run_team

app = FastAPI()

OLLAMA_URL = os.environ.get("OLLAMA_URL", "http://localhost:11434")
DEFAULT_MODEL = os.environ.get("MULTIAGENT_MODEL", "llama3.2:3b")


class RunRequest(BaseModel):
    message: str
    model: str | None = None
    agents: list[dict] | None = None


@app.get("/health")
def health():
    return {"status": "ok"}


@app.post("/run")
async def run(req: RunRequest):
    model = (req.model or DEFAULT_MODEL).removeprefix("ollama/")

    async def stream():
        async for chunk in run_team(
            message=req.message,
            model=model,
            ollama_url=OLLAMA_URL,
            agent_configs=req.agents,
        ):
            yield json.dumps(chunk) + "\n"

    return StreamingResponse(stream(), media_type="application/x-ndjson")
