import os
from typing import Any
import httpx

CONTROL_PLANE_URL = os.getenv("CONTROL_PLANE_URL", "http://localhost:8080")


async def fetch_graph(account_id: str = "", region: str = "") -> dict[str, Any]:
    """Read-only tool: fetches normalized AWS nodes and edges from Control Plane."""
    params = {}
    if account_id:
        params["account_id"] = account_id
    if region:
        params["region"] = region

    async with httpx.AsyncClient(timeout=15.0) as client:
        resp = await client.get(f"{CONTROL_PLANE_URL}/api/v1/graph", params=params)
        resp.raise_for_status()
        return resp.json()


async def fetch_accounts() -> list[dict[str, Any]]:
    """Read-only tool: fetches connected AWS accounts metadata (no credentials)."""
    async with httpx.AsyncClient(timeout=10.0) as client:
        resp = await client.get(f"{CONTROL_PLANE_URL}/api/v1/accounts")
        resp.raise_for_status()
        return resp.json().get("accounts", [])
