import asyncio
import unittest
from types import SimpleNamespace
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

    def test_cost_analyst_uses_account_cost_tool(self):
        mock_graph = {
            "nodes": [
                {
                    "id": "1",
                    "resource_type": "aws_instance",
                    "name": "stopped-worker",
                    "native_id": "i-0123",
                    "status": "stopped",
                    "attributes": {},
                }
            ],
            "edges": [],
        }
        mock_cost = {
            "currency": "USD",
            "total_cost": 42.50,
            "services": [{"service": "Amazon EC2", "amount": 30.00, "unit": "USD"}],
            "daily": [],
        }
        with (
            patch("app.graph.fetch_graph", new=AsyncMock(return_value=mock_graph)),
            patch("app.graph.fetch_accounts", new=AsyncMock(return_value=[{"id": "acc-1", "aws_account_id": "123456789012"}])),
            patch("app.graph.fetch_account_cost", new=AsyncMock(return_value=mock_cost)),
            patch("app.graph._try_llm", new=AsyncMock(return_value=None)),
        ):
            res = asyncio.run(run_ai_engineer("acc-1", "", "How can I optimize my AWS cost?"))
            self.assertEqual(res.agent, "Cost Analyst")
            self.assertEqual(res.intent, "cost_optimize")
            self.assertIn("42.50 USD", res.reply)
            self.assertTrue(any("Stopped EC2" in f.title for f in res.findings))

    def test_configuration_analyst_uses_audit_logs_tool(self):
        mock_graph = {
            "nodes": [{"id": "1", "resource_type": "aws_vpc", "name": "main-vpc"}],
            "edges": [{"source_id": "1", "target_id": "2", "edge_type": "DEPLOYED_IN"}],
        }
        mock_logs = [
            {"action": "stack.drift_check", "decision": "allowed"},
        ]
        with (
            patch("app.graph.fetch_graph", new=AsyncMock(return_value=mock_graph)),
            patch("app.graph.fetch_accounts", new=AsyncMock(return_value=[])),
            patch("app.graph.fetch_audit_logs", new=AsyncMock(return_value=mock_logs)),
        ):
            res = asyncio.run(run_ai_engineer("", "", "Explain the current architecture and recent changes"))
            self.assertEqual(res.agent, "Configuration Analyst")
            self.assertEqual(res.intent, "explain_infra")
            self.assertIn("stack.drift_check", res.reply)

    def test_per_request_api_key_mode_forwards_key_and_model(self):
        fake_response = SimpleNamespace(
            choices=[SimpleNamespace(message=SimpleNamespace(content="Gemini live response"))]
        )
        mock_acompletion = AsyncMock(return_value=fake_response)
        with (
            patch("app.graph.fetch_graph", new=AsyncMock(return_value={"nodes": [], "edges": []})),
            patch("app.graph.fetch_accounts", new=AsyncMock(return_value=[])),
            patch("app.graph.litellm.acompletion", new=mock_acompletion),
        ):
            res = asyncio.run(
                run_ai_engineer(
                    "",
                    "",
                    "Explain my architecture",
                    llm_mode="api_key",
                    llm_provider="gemini",
                    llm_model="gemini/gemini-2.5-flash",
                    llm_api_key="test-gemini-key",
                )
            )
            self.assertTrue(res.used_llm)
            self.assertEqual(res.reply, "Gemini live response")
            mock_acompletion.assert_awaited_once()
            kwargs = mock_acompletion.call_args.kwargs
            self.assertEqual(kwargs["model"], "gemini/gemini-2.5-flash")
            self.assertEqual(kwargs["api_key"], "test-gemini-key")

    def test_per_request_ollama_mode_forwards_api_base(self):
        fake_response = SimpleNamespace(
            choices=[SimpleNamespace(message=SimpleNamespace(content="Ollama live response"))]
        )
        mock_acompletion = AsyncMock(return_value=fake_response)
        with (
            patch("app.graph.fetch_graph", new=AsyncMock(return_value={"nodes": [], "edges": []})),
            patch("app.graph.fetch_accounts", new=AsyncMock(return_value=[])),
            patch("app.graph.litellm.acompletion", new=mock_acompletion),
        ):
            res = asyncio.run(
                run_ai_engineer(
                    "",
                    "",
                    "Explain my architecture",
                    llm_mode="ollama",
                    llm_provider="ollama",
                    llm_model="ollama_chat/qwen3:8b",
                    ollama_base_url="http://localhost:11434",
                )
            )
            self.assertTrue(res.used_llm)
            self.assertEqual(res.reply, "Ollama live response")
            mock_acompletion.assert_awaited_once()
            kwargs = mock_acompletion.call_args.kwargs
            self.assertEqual(kwargs["model"], "ollama_chat/qwen3:8b")
            self.assertEqual(kwargs["api_base"], "http://localhost:11434")
            self.assertNotIn("api_key", kwargs)


if __name__ == "__main__":
    unittest.main()
