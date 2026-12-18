package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/infraview/cloud-platform/services/control-plane/internal/auth"
	"github.com/infraview/cloud-platform/services/control-plane/internal/ws"
)

func TestAuthFailsClosedByDefault(t *testing.T) {
	t.Setenv("AUTH_MODE", "")
	t.Setenv("INFRAVIEW_JWT_SECRET", "test-jwt-secret-at-least-32-characters-long")

	router := NewRouter(nil, nil, nil, ws.NewHub())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when AUTH_MODE unset and no token, got %d", rec.Code)
	}
}

func TestCORSRejectsDisallowedOrigin(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.infraview.example")
	t.Setenv("AUTH_MODE", "local")

	router := NewRouter(nil, nil, nil, ws.NewHub())

	badReq := httptest.NewRequest(http.MethodOptions, "/api/v1/accounts", nil)
	badReq.Header.Set("Origin", "https://evil.example")
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed CORS preflight, got %d", badRec.Code)
	}

	goodReq := httptest.NewRequest(http.MethodOptions, "/api/v1/accounts", nil)
	goodReq.Header.Set("Origin", "https://app.infraview.example")
	goodRec := httptest.NewRecorder()
	router.ServeHTTP(goodRec, goodReq)
	if got := goodRec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.infraview.example" {
		t.Fatalf("expected allowed origin header, got %q", got)
	}
	if got := goodRec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("expected Access-Control-Allow-Credentials=true, got %q", got)
	}
}

func TestOversizedBodyRejected(t *testing.T) {
	t.Setenv("AUTH_MODE", "local")
	router := NewRouter(nil, nil, nil, ws.NewHub())

	bigBody := `{"message":"` + strings.Repeat("a", 2<<20) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ai/chat", strings.NewReader(bigBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 400/413 for oversized request body, got %d", rec.Code)
	}
}

func TestWSTicketSingleUse(t *testing.T) {
	ticket, err := auth.IssueWSTicket(auth.Principal{Subject: "alice", Role: auth.RoleViewer})
	if err != nil {
		t.Fatalf("IssueWSTicket failed: %v", err)
	}
	p, ok := auth.ConsumeWSTicket(ticket)
	if !ok || p.Subject != "alice" {
		t.Fatalf("expected valid ticket consumption, got ok=%v principal=%+v", ok, p)
	}
	if _, ok := auth.ConsumeWSTicket(ticket); ok {
		t.Fatal("expected second ConsumeWSTicket call to fail (single-use)")
	}
}
