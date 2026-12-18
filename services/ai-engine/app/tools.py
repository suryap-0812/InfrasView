import os
from typing import Any
from urllib.parse import quote
import httpx

CONTROL_PLANE_URL = os.getenv("CONTROL_PLANE_URL", "http://localhost:8080")


def _service_headers() -> dict[str, str]:
    tok = os.getenv("INFRAVIEW_SERVICE_TOKEN", "").strip()
    if tok:
        return {"X-InfraView-Service-Token": tok}
    return {}


async def fetch_graph(account_id: str = "", region: str = "") -> dict[str, Any]:
    """Read-only tool: fetches normalized AWS nodes and edges from Control Plane."""
    params = {}
    if account_id:
        params["account_id"] = account_id
    if region:
        params["region"] = region

    async with httpx.AsyncClient(timeout=15.0) as client:
        resp = await client.get(
            f"{CONTROL_PLANE_URL}/api/v1/graph",
            params=params,
            headers=_service_headers(),
        )
        resp.raise_for_status()
        return resp.json()


async def fetch_accounts() -> list[dict[str, Any]]:
    """Read-only tool: fetches connected AWS accounts metadata (no credentials)."""
    async with httpx.AsyncClient(timeout=10.0) as client:
        resp = await client.get(
            f"{CONTROL_PLANE_URL}/api/v1/accounts",
            headers=_service_headers(),
        )
        resp.raise_for_status()
        return resp.json().get("accounts", [])


async def fetch_account_cost(account_id: str) -> dict[str, Any]:
    """Read-only tool: fetches Cost Explorer breakdown for a connected AWS account."""
    if not account_id:
        return {}
    safe_id = quote(account_id, safe="")
    async with httpx.AsyncClient(timeout=15.0) as client:
        resp = await client.get(
            f"{CONTROL_PLANE_URL}/api/v1/accounts/{safe_id}/cost",
            headers=_service_headers(),
        )
        resp.raise_for_status()
        return resp.json()


async def fetch_audit_logs() -> list[dict[str, Any]]:
    """Read-only tool: fetches recent immutable audit log entries from Control Plane."""
    async with httpx.AsyncClient(timeout=10.0) as client:
        resp = await client.get(
            f"{CONTROL_PLANE_URL}/api/v1/audit-logs",
            headers=_service_headers(),
        )
        resp.raise_for_status()
        return resp.json().get("audit_logs", [])
