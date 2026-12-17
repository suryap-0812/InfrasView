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


async def fetch_account_cost(account_id: str, days: int = 30) -> dict[str, Any]:
    """Read-only tool: fetches Cost Explorer spend summary for a connected account."""
    if not account_id:
        return {"total_cost": 0.0, "currency": "USD", "services": [], "daily": []}
    async with httpx.AsyncClient(timeout=20.0) as client:
        resp = await client.get(
            f"{CONTROL_PLANE_URL}/api/v1/accounts/{account_id}/cost",
            params={"days": days},
        )
        resp.raise_for_status()
        return resp.json()


async def fetch_audit_logs(limit: int = 20) -> list[dict[str, Any]]:
    """Read-only tool: fetches recent control-plane audit log entries."""
    async with httpx.AsyncClient(timeout=10.0) as client:
        resp = await client.get(
            f"{CONTROL_PLANE_URL}/api/v1/audit-logs",
            params={"limit": limit},
        )
        resp.raise_for_status()
        return resp.json().get("audit_logs", [])
