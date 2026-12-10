import asyncio
import unittest
from unittest.mock import AsyncMock, patch

from app.graph import run_ai_engineer


class TestAIEngineGraph(unittest.TestCase):
    def test_planner_returns_valid_draft_spec(self):
        with (
            patch("app.graph.fetch_graph", new=AsyncMock(return_value={"nodes": [], "edges": []})),
            patch("app.graph.fetch_accounts", new=AsyncMock(return_value=[{"aws_account_id": "123456789012", "enabled_regions": ["us-east-1"]}])),
        ):
            res = asyncio.run(run_ai_engineer("", "", "Deploy a PostgreSQL database and VPC"))
            self.assertEqual(res.agent, "Infrastructure Planner")
            self.assertEqual(res.intent, "plan_infra")
            self.assertIsNotNone(res.draft_spec)
            self.assertTrue(any(n.type == "aws_db_instance" for n in res.draft_spec.nodes))

    def test_security_analyst_flags_public_rds(self):
        mock_graph = {
            "nodes": [
                {
                    "id": "1",
                    "resource_type": "aws_db_instance",
                    "name": "prod-db",
                    "native_id": "prod-db",
                    "attributes": {"publicly_accessible": True, "storage_encrypted": False},
                }
            ],
            "edges": [],
        }
        with (
            patch("app.graph.fetch_graph", new=AsyncMock(return_value=mock_graph)),
            patch("app.graph.fetch_accounts", new=AsyncMock(return_value=[])),
        ):
            res = asyncio.run(run_ai_engineer("", "", "Check for security misconfigurations"))
            self.assertEqual(res.agent, "Security Analyst")
            self.assertGreaterEqual(len(res.findings), 2)


if __name__ == "__main__":
    unittest.main()
