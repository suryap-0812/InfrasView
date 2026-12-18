package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/infraview/cloud-platform/services/control-plane/internal/auth"
	"github.com/infraview/cloud-platform/services/control-plane/internal/ws"
)

func TestRouterRBACEnforcement(t *testing.T) {
	const secret = "router-rbac-test-secret-at-least-32-chars"
	t.Setenv("AUTH_MODE", "jwt")
	t.Setenv("INFRAVIEW_JWT_SECRET", secret)

	viewerTok, _ := auth.SignHS256JWT(secret, "viewer-1", auth.RoleViewer, time.Now().Add(time.Hour))
	operatorTok, _ := auth.SignHS256JWT(secret, "operator-1", auth.RoleOperator, time.Now().Add(time.Hour))
	approverTok, _ := auth.SignHS256JWT(secret, "approver-1", auth.RoleApprover, time.Now().Add(time.Hour))

	router := NewRouter(nil, nil, nil, ws.NewHub())

	t.Run("unauthenticated rejected on api v1", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("viewer denied operator and approver routes", func(t *testing.T) {
		for _, tc := range []struct {
			method string
			path   string
		}{
			{http.MethodPost, "/api/v1/accounts/123/sync"},
			{http.MethodPost, "/api/v1/stacks"},
			{http.MethodPost, "/api/v1/stacks/123/plan"},
			{http.MethodPost, "/api/v1/deployments/123/approve"},
			{http.MethodPost, "/api/v1/deployments/123/reject"},
			{http.MethodDelete, "/api/v1/accounts/123"},
		} {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Authorization", "Bearer "+viewerTok)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s: expected 403 for viewer, got %d", tc.method, tc.path, rec.Code)
			}
		}
	})

	t.Run("operator allowed operator routes and denied approver routes", func(t *testing.T) {
		// Operator allowed on POST /api/v1/accounts/external-id (does not touch DB)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/accounts/external-id", nil)
		req.Header.Set("Authorization", "Bearer "+operatorTok)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/v1/accounts/external-id: expected 200 for operator, got %d (%s)", rec.Code, rec.Body.String())
		}

		// Operator allowed past RBAC on POST /api/v1/stacks (invalid JSON returns 400, not 401/403)
		req2 := httptest.NewRequest(http.MethodPost, "/api/v1/stacks", strings.NewReader("{bad"))
		req2.Header.Set("Authorization", "Bearer "+operatorTok)
		rec2 := httptest.NewRecorder()
		router.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusBadRequest {
			t.Fatalf("POST /api/v1/stacks: expected 400 (past RBAC) for operator, got %d", rec2.Code)
		}

		// Operator denied on approver routes
		for _, tc := range []struct {
			method string
			path   string
		}{
			{http.MethodPost, "/api/v1/deployments/123/approve"},
			{http.MethodPost, "/api/v1/deployments/123/reject"},
			{http.MethodDelete, "/api/v1/accounts/123"},
		} {
			r := httptest.NewRequest(tc.method, tc.path, nil)
			r.Header.Set("Authorization", "Bearer "+operatorTok)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			if w.Code != http.StatusForbidden {
				t.Fatalf("%s %s: expected 403 for operator, got %d", tc.method, tc.path, w.Code)
			}
		}
	})

	t.Run("approver passes RBAC on operator routes", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/accounts/external-id", nil)
		req.Header.Set("Authorization", "Bearer "+approverTok)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for approver, got %d", rec.Code)
		}
	})
}
