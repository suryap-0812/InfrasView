package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/infraview/cloud-platform/services/control-plane/internal/auth"
	"github.com/infraview/cloud-platform/services/control-plane/internal/store"
)

type aiChatReq struct {
	AccountID     string `json:"account_id"`
	Region        string `json:"region"`
	Message       string `json:"message"`
	LLMMode       string `json:"llm_mode,omitempty"`
	LLMProvider   string `json:"llm_provider,omitempty"`
	LLMModel      string `json:"llm_model,omitempty"`
	LLMApiKey     string `json:"llm_api_key,omitempty"`
	OllamaBaseURL string `json:"ollama_base_url,omitempty"`
}

func (s *Server) handleAIChat(w http.ResponseWriter, r *http.Request) {
	var req aiChatReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Message == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}
	if len(req.Message) > 4000 {
		writeError(w, http.StatusBadRequest, "message exceeds 4000 character limit")
		return
	}

	aiURL := os.Getenv("AI_ENGINE_URL")
	if aiURL == "" {
		aiURL = "http://localhost:8082"
	}

	payload, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, aiURL+"/v1/chat", bytes.NewReader(payload))
	if err != nil {
		writeSafeError(w, r, http.StatusInternalServerError, "failed to build AI request", err)
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if svcToken := os.Getenv("INFRAVIEW_SERVICE_TOKEN"); svcToken != "" {
		httpReq.Header.Set("X-InfraView-Service-Token", svcToken)
	}

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		writeSafeError(w, r, http.StatusBadGateway, "AI engine is currently unavailable", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		writeSafeError(w, r, http.StatusBadGateway, "failed to read AI response", err)
		return
	}

	var parsed map[string]any
	_ = json.Unmarshal(body, &parsed)

	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: middleware.GetReqID(r.Context()),
		ActorType:     "ai_agent",
		ActorID:       auth.ActorIDFromContext(r.Context()),
		Action:        "ai.chat",
		TargetType:    "aws_account",
		TargetID:      req.AccountID,
		Decision:      "allowed",
		Details: map[string]any{
			"agent":          parsed["agent"],
			"intent":         parsed["intent"],
			"llm_mode":       req.LLMMode,
			"llm_provider":   req.LLMProvider,
			"has_draft_spec": parsed["draft_spec"] != nil,
		},
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}
