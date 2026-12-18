import os
import unittest
from unittest.mock import AsyncMock, patch
from fastapi.testclient import TestClient

from app.main import app
from app.schemas import ChatResponse


class TestAIEngineSecurity(unittest.TestCase):
    def setUp(self):
        self.client = TestClient(app)

    def test_chat_rejects_missing_service_token(self):
        with patch.dict(os.environ, {"INFRAVIEW_SERVICE_TOKEN": "test-svc-secret", "AUTH_MODE": "jwt"}):
            resp = self.client.post("/v1/chat", json={"message": "hello"})
            self.assertEqual(resp.status_code, 401)

    def test_chat_rejects_oversized_message(self):
        with patch.dict(os.environ, {"INFRAVIEW_SERVICE_TOKEN": "test-svc-secret", "AUTH_MODE": "jwt"}):
            resp = self.client.post(
                "/v1/chat",
                headers={"X-InfraView-Service-Token": "test-svc-secret"},
                json={"message": "x" * 4001},
            )
            self.assertEqual(resp.status_code, 422)

    def test_chat_allows_valid_service_token(self):
        mock_res = ChatResponse(agent="Configuration Analyst", intent="explain_infra", reply="ok")
        with (
            patch.dict(os.environ, {"INFRAVIEW_SERVICE_TOKEN": "test-svc-secret", "AUTH_MODE": "jwt"}),
            patch("app.main.run_ai_engineer", new=AsyncMock(return_value=mock_res)),
        ):
            resp = self.client.post(
                "/v1/chat",
                headers={"X-InfraView-Service-Token": "test-svc-secret"},
                json={"message": "Explain my VPC"},
            )
            self.assertEqual(resp.status_code, 200)
            self.assertEqual(resp.json()["agent"], "Configuration Analyst")


if __name__ == "__main__":
    unittest.main()
