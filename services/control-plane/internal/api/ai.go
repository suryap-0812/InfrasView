package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/infraview/cloud-platform/services/control-plane/internal/store"
)

type aiChatReq struct {
	AccountID string `json:"account_id"`
	Region    string `json:"region"`
	Message   string `json:"message"`
}

func (s *Server) handleAIChat(w http.ResponseWriter, r *http.Request) {
	var req aiChatReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Message == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}

	aiURL := os.Getenv("AI_ENGINE_URL")
	if aiURL == "" {
		aiURL = "http://localhost:8082"
	}

	payload, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, aiURL+"/v1/chat", bytes.NewReader(payload))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		writeError(w, http.StatusBadGateway, "AI engine unreachable at "+aiURL+": "+err.Error())
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		writeError(w, http.StatusBadGateway, "failed to read AI response")
		return
	}

	var parsed map[string]any
	_ = json.Unmarshal(body, &parsed)

	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: middleware.GetReqID(r.Context()),
		ActorType:     "ai_agent",
		ActorID:       "ai-cloud-engineer",
		Action:        "ai.chat",
		TargetType:    "aws_account",
		TargetID:      req.AccountID,
		Decision:      "allowed",
		Details: map[string]any{
			"agent":  parsed["agent"],
			"intent": parsed["intent"],
			"has_draft_spec": parsed["draft_spec"] != nil,
		},
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}
