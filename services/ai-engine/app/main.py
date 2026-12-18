import hmac
import os
import time
from collections import defaultdict
from pathlib import Path
from dotenv import load_dotenv
from fastapi import FastAPI, Header, HTTPException, Request
from fastapi.responses import JSONResponse

for _env_candidate in (
    Path(__file__).resolve().parents[3] / "deployments" / "local" / ".env",
    Path.cwd() / "deployments" / "local" / ".env",
    Path.cwd() / ".env",
):
    if _env_candidate.is_file():
        load_dotenv(_env_candidate, override=False)
        break

from .graph import run_ai_engineer
from .schemas import ChatRequest, ChatResponse

app = FastAPI(title="InfraView AI Cloud Engineer", version="0.2.0")

_RATE_BUCKETS: dict[str, list[float]] = defaultdict(list)


@app.middleware("http")
async def limit_body_and_rate(request: Request, call_next):
    content_len = request.headers.get("content-length")
    if content_len and content_len.isdigit() and int(content_len) > 65536:
        return JSONResponse(status_code=413, content={"detail": "Request payload too large"})

    if request.url.path != "/healthz":
        client_ip = request.client.host if request.client else "unknown"
        now = time.time()
        window = [t for t in _RATE_BUCKETS[client_ip] if now - t < 60.0]
        if len(window) >= 60:
            _RATE_BUCKETS[client_ip] = window
            return JSONResponse(status_code=429, content={"detail": "Rate limit exceeded"})
        window.append(now)
        _RATE_BUCKETS[client_ip] = window

    return await call_next(request)


def _verify_service_token(x_infraview_service_token: str | None) -> None:
    expected = os.getenv("INFRAVIEW_SERVICE_TOKEN", "").strip()
    auth_mode = os.getenv("AUTH_MODE", "jwt").strip().lower()
    if auth_mode == "local" and not expected:
        return
    if not expected:
        raise HTTPException(status_code=500, detail="INFRAVIEW_SERVICE_TOKEN is not configured")
    if not x_infraview_service_token or not hmac.compare_digest(x_infraview_service_token, expected):
        raise HTTPException(status_code=401, detail="Unauthorized service token")


@app.get("/healthz")
async def healthz():
    return {"status": "ok", "service": "ai-engine"}


@app.post("/v1/chat", response_model=ChatResponse)
async def chat(
    req: ChatRequest,
    x_infraview_service_token: str | None = Header(default=None),
):
    _verify_service_token(x_infraview_service_token)
    return await run_ai_engineer(
        account_id=req.account_id or "",
        region=req.region or "",
        message=req.message,
        llm_mode=req.llm_mode or "auto",
        llm_provider=req.llm_provider or "",
        llm_model=req.llm_model or "",
        llm_api_key=req.llm_api_key or "",
        ollama_base_url=req.ollama_base_url or "",
    )
