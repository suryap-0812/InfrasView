package api

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/infraview/cloud-platform/services/control-plane/internal/auth"
	"github.com/infraview/cloud-platform/services/control-plane/internal/crypto"
	"github.com/infraview/cloud-platform/services/control-plane/internal/store"
	"github.com/infraview/cloud-platform/services/control-plane/internal/workflow"
	"github.com/infraview/cloud-platform/services/control-plane/internal/ws"
	"github.com/infraview/cloud-platform/services/discovery-engine/pkg/discovery"
	"github.com/infraview/cloud-platform/services/infrastructure-engine/pkg/infra"
)

type Server struct {
	store             *store.Store
	discovery         *discovery.Service
	infra             *infra.Engine
	hub               *ws.Hub
	wf                *workflow.Client
	httpRequestsTotal atomic.Uint64
	driftChecksTotal  atomic.Uint64
}

func NewRouter(st *store.Store, disc *discovery.Service, inf *infra.Engine, hub *ws.Hub) http.Handler {
	s := &Server{
		store:     st,
		discovery: disc,
		infra:     inf,
		hub:       hub,
		wf:        workflow.NewClientFromEnv(),
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware)
	r.Use(maxBodyMiddleware(1 << 20))
	r.Use(rateLimitMiddleware())
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			s.httpRequestsTotal.Add(1)
			next.ServeHTTP(w, req)
		})
	})

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "control-plane"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(auth.AuthenticateMiddleware())

		// Viewer+ endpoints (all GET endpoints + read-only AI chat)
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireRole(auth.RoleViewer))

			r.Get("/accounts", s.handleListAccounts)
			r.Get("/accounts/{id}/cost", s.handleGetAccountCost)
			r.Get("/resources", s.handleListResources)
			r.Get("/resources/{id}", s.handleGetResource)
			r.Get("/resources/{id}/metrics", s.handleGetResourceMetrics)
			r.Get("/resources/{id}/history", s.handleGetResourceHistory)
			r.Get("/graph", s.handleGetGraph)
			r.Get("/audit-logs", s.handleListAuditLogs)
			r.Get("/intelligence/findings", s.handleGetIntelligenceFindings)
			r.Get("/stacks", s.handleListStacks)
			r.Get("/stacks/{id}/deployments", s.handleListDeployments)
			r.Post("/ai/chat", s.handleAIChat)
			r.Post("/ws/ticket", s.handleWSTicket)
			r.Get("/ws", s.hub.HandleWS)
			r.Get("/metrics", s.handleMetrics)
		})

		// Operator+ endpoints (account connect/sync, stack mutations, compile/plan/drift)
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireRole(auth.RoleOperator))

			r.Post("/accounts/external-id", s.handleGenerateExternalID)
			r.Post("/accounts", s.handleConnectAccount)
			r.Patch("/accounts/{id}", s.handleUpdateAccount)
			r.Post("/accounts/{id}/sync", s.handleSyncAccount)

			r.Post("/stacks", s.handleSaveStack)
			r.Post("/stacks/compile", s.handleCompileSpec)
			r.Post("/stacks/{id}/plan", s.handlePlanStack)
			r.Post("/stacks/{id}/policy-check", s.handlePolicyCheckStack)
			r.Post("/stacks/{id}/drift", s.handleCheckStackDrift)
		})

		// Approver-only endpoints (approve/reject deployments, delete account)
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireRole(auth.RoleApprover))

			r.Delete("/accounts/{id}", s.handleDeleteAccount)
			r.Post("/deployments/{id}/approve", s.handleApproveDeployment)
			r.Post("/deployments/{id}/reject", s.handleRejectDeployment)
		})
	})

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	allowed := ws.AllowedOrigins()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-InfraView-Service-Token")
		}
		if r.Method == http.MethodOptions {
			if origin != "" && !allowed[origin] {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func maxBodyMiddleware(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func rateLimitMiddleware() func(http.Handler) http.Handler {
	rpm := 120
	if raw := os.Getenv("RATE_LIMIT_RPM"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			rpm = v
		}
	}
	type bucket struct {
		count   int
		resetAt time.Time
	}
	var mu sync.Mutex
	buckets := make(map[string]*bucket)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/healthz" {
				next.ServeHTTP(w, r)
				return
			}
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			now := time.Now()
			mu.Lock()
			b, ok := buckets[ip]
			if !ok || now.After(b.resetAt) {
				b = &bucket{count: 0, resetAt: now.Add(time.Minute)}
				buckets[ip] = b
			}
			b.count++
			allowed := b.count <= rpm
			mu.Unlock()

			if !allowed {
				writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Server) handleWSTicket(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	ticket, err := auth.IssueWSTicket(p)
	if err != nil {
		writeSafeError(w, r, http.StatusInternalServerError, "failed to issue websocket ticket", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ticket": ticket})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeSafeError(w http.ResponseWriter, r *http.Request, status int, publicMsg string, err error) {
	if err != nil {
		log.Printf("req=%s status=%d msg=%q err=%v", middleware.GetReqID(r.Context()), status, publicMsg, err)
	}
	writeError(w, status, publicMsg)
}

func (s *Server) handleGenerateExternalID(w http.ResponseWriter, _ *http.Request) {
	extID, err := crypto.GenerateExternalID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate external id")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"external_id": extID})
}

type connectAccountReq struct {
	Alias          string   `json:"alias"`
	ReadRoleARN    string   `json:"read_role_arn"`
	WriteRoleARN   *string  `json:"write_role_arn,omitempty"`
	ExternalID     string   `json:"external_id"`
	EnabledRegions []string `json:"enabled_regions"`
}

func (s *Server) handleConnectAccount(w http.ResponseWriter, r *http.Request) {
	var req connectAccountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Alias == "" || req.ReadRoleARN == "" || req.ExternalID == "" {
		writeError(w, http.StatusBadRequest, "alias, read_role_arn, and external_id are required")
		return
	}
	if len(req.EnabledRegions) == 0 {
		req.EnabledRegions = []string{"us-east-1"}
	}

	corrID := middleware.GetReqID(r.Context())
	if corrID == "" {
		corrID = uuid.NewString()
	}

	actorID := auth.ActorIDFromContext(r.Context())

	// Real STS AssumeRole + GetCallerIdentity validation
	ident, err := s.discovery.ValidateRole(r.Context(), req.ReadRoleARN, req.ExternalID, req.EnabledRegions[0])
	if err != nil {
		_ = s.store.WriteAuditLog(context.Background(), store.AuditLogEntry{
			CorrelationID: corrID,
			ActorType:     "user",
			ActorID:       actorID,
			Action:        "aws_account.connect",
			TargetType:    "aws_role",
			TargetID:      req.ReadRoleARN,
			Decision:      "denied",
			Details:       map[string]any{"error": err.Error()},
		})
		writeError(w, http.StatusBadRequest, "AWS STS validation failed: "+err.Error())
		return
	}

	encExtID, err := crypto.EncryptSecret(req.ExternalID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encrypt external id")
		return
	}

	acc := &store.AWSAccount{
		AWSAccountID:        ident.AccountID,
		Alias:               req.Alias,
		ReadRoleARN:         req.ReadRoleARN,
		WriteRoleARN:        req.WriteRoleARN,
		ExternalIDHash:      crypto.HashExternalID(req.ExternalID),
		ExternalIDEncrypted: encExtID,
		EnabledRegions:      req.EnabledRegions,
	}
	if err := s.store.CreateAccount(r.Context(), acc); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save account: "+err.Error())
		return
	}

	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: corrID,
		ActorType:     "user",
		ActorID:       actorID,
		Action:        "aws_account.connect",
		TargetType:    "aws_account",
		TargetID:      acc.ID,
		Decision:      "allowed",
		Details:       map[string]any{"aws_account_id": ident.AccountID, "assumed_arn": ident.ARN},
	})
	s.hub.Broadcast("account.connected", acc)

	writeJSON(w, http.StatusCreated, acc)
}

func (s *Server) handleListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := s.store.ListAccounts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if accounts == nil {
		accounts = []store.AWSAccount{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"accounts": accounts})
}

func (s *Server) handleUpdateAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		WriteRoleARN string `json:"write_role_arn"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	acc, err := s.store.UpdateAccountWriteRole(r.Context(), id, req.WriteRoleARN)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.store.DeleteAccount(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: middleware.GetReqID(r.Context()),
		ActorType:     "user",
		ActorID:       auth.ActorIDFromContext(r.Context()),
		Action:        "aws_account.disconnect",
		TargetType:    "aws_account",
		TargetID:      id,
		Decision:      "allowed",
	})
	writeJSON(w, http.StatusOK, map[string]string{"status": "disconnected"})
}

func (s *Server) handleSyncAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	acc, err := s.store.GetAccount(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}

	extID, err := crypto.DecryptSecret(acc.ExternalIDEncrypted)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to decrypt external id")
		return
	}

	wfRes := s.wf.DispatchDiscoverySync(r.Context(), acc.ID)

	result, err := s.discovery.DiscoverAccount(r.Context(), acc.AWSAccountID, acc.ReadRoleARN, extID, acc.EnabledRegions)
	if err != nil {
		writeError(w, http.StatusBadGateway, "discovery failed: "+err.Error())
		return
	}

	stats, err := s.store.ReconcileDiscovery(r.Context(), acc.ID, result)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "reconcile failed: "+err.Error())
		return
	}

	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: middleware.GetReqID(r.Context()),
		ActorType:     "user",
		ActorID:       auth.ActorIDFromContext(r.Context()),
		Action:        "aws_account.sync",
		TargetType:    "aws_account",
		TargetID:      acc.ID,
		Decision:      "allowed",
		Details:       map[string]any{"stats": stats, "warnings": result.Warnings, "workflow_id": wfRes.WorkflowID},
	})
	s.hub.Broadcast("discovery.updated", map[string]any{"account_id": acc.ID, "stats": stats})

	writeJSON(w, http.StatusOK, map[string]any{
		"account_id": acc.ID,
		"stats":      stats,
		"warnings":   result.Warnings,
		"synced_at":  result.SyncedAt,
		"workflow":   wfRes,
	})
}

func (s *Server) handleListResources(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := s.store.ListResources(r.Context(), store.ResourceFilter{
		AccountID:      q.Get("account_id"),
		Region:         q.Get("region"),
		Service:        q.Get("service"),
		OwnershipState: q.Get("ownership"),
		Query:          q.Get("q"),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if res == nil {
		res = []store.Resource{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"resources": res, "count": len(res)})
}

func (s *Server) handleGetResource(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	detail, err := s.store.GetResourceDetail(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleGetGraph(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	graph, err := s.store.GetGraph(r.Context(), q.Get("account_id"), q.Get("region"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if graph.Nodes == nil {
		graph.Nodes = []store.Resource{}
	}
	if graph.Edges == nil {
		graph.Edges = []store.ResourceEdge{}
	}
	writeJSON(w, http.StatusOK, graph)
}

func (s *Server) handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := s.store.ListAuditLogs(r.Context(), 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if logs == nil {
		logs = []store.AuditLogEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit_logs": logs})
}
