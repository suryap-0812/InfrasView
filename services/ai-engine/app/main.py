from fastapi import FastAPI
from .graph import run_ai_engineer
from .schemas import ChatRequest, ChatResponse

app = FastAPI(title="InfraView AI Cloud Engineer", version="0.1.0")


@app.get("/healthz")
async def healthz():
    return {"status": "ok", "service": "ai-engine"}


@app.post("/v1/chat", response_model=ChatResponse)
async def chat(req: ChatRequest):
    return await run_ai_engineer(
        account_id=req.account_id or "",
        region=req.region or "",
        message=req.message,
    )
