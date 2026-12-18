package auth

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func okHandler(w http.ResponseWriter, r *http.Request) {
	p, _ := FromContext(r.Context())
	w.Header().Set("X-Subject", p.Subject)
	w.Header().Set("X-Role", p.Role)
	w.WriteHeader(http.StatusOK)
}

func TestAuthenticateLocalMode(t *testing.T) {
	// Empty AUTH_MODE now fails closed to JWT (401 without token)
	t.Setenv("AUTH_MODE", "")
	t.Setenv("INFRAVIEW_JWT_SECRET", "test-infraview-secret-key-at-least-32-chars")
	h := AuthenticateMiddleware()(RequireRole(RoleApprover)(http.HandlerFunc(okHandler)))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/deployments/1/approve", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when AUTH_MODE is empty (fail-closed), got %d (%s)", rec.Code, rec.Body.String())
	}

	// Explicit AUTH_MODE=local attaches local-admin with approver role
	t.Setenv("AUTH_MODE", "local")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 in explicit local mode, got %d", rec2.Code)
	}
	if rec2.Header().Get("X-Subject") != "local-admin" || rec2.Header().Get("X-Role") != RoleApprover {
		t.Fatalf("unexpected principal headers: sub=%q role=%q", rec2.Header().Get("X-Subject"), rec2.Header().Get("X-Role"))
	}
}

func TestAuthenticateJWTAndRBAC(t *testing.T) {
	const secret = "test-infraview-secret-key-at-least-32-chars"
	t.Setenv("AUTH_MODE", "jwt")
	t.Setenv("INFRAVIEW_JWT_SECRET", secret)

	viewerTok, err := SignHS256JWT(secret, "alice", RoleViewer, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("sign viewer jwt: %v", err)
	}
	operatorTok, err := SignHS256JWT(secret, "bob", RoleOperator, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("sign operator jwt: %v", err)
	}
	approverTok, err := SignHS256JWT(secret, "carol", RoleApprover, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("sign approver jwt: %v", err)
	}

	tests := []struct {
		name     string
		token    string
		minRole  string
		wantCode int
		wantSub  string
	}{
		{"viewer on viewer", viewerTok, RoleViewer, http.StatusOK, "alice"},
		{"viewer on operator", viewerTok, RoleOperator, http.StatusForbidden, ""},
		{"viewer on approver", viewerTok, RoleApprover, http.StatusForbidden, ""},
		{"operator on viewer", operatorTok, RoleViewer, http.StatusOK, "bob"},
		{"operator on operator", operatorTok, RoleOperator, http.StatusOK, "bob"},
		{"operator on approver", operatorTok, RoleApprover, http.StatusForbidden, ""},
		{"approver on viewer", approverTok, RoleViewer, http.StatusOK, "carol"},
		{"approver on operator", approverTok, RoleOperator, http.StatusOK, "carol"},
		{"approver on approver", approverTok, RoleApprover, http.StatusOK, "carol"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := AuthenticateMiddleware()(RequireRole(tc.minRole)(http.HandlerFunc(okHandler)))
			req := httptest.NewRequest(http.MethodGet, "/api/v1/stacks", nil)
			req.Header.Set("Authorization", "Bearer "+tc.token)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("expected %d, got %d (%s)", tc.wantCode, rec.Code, rec.Body.String())
			}
			if tc.wantSub != "" && rec.Header().Get("X-Subject") != tc.wantSub {
				t.Fatalf("expected subject %q, got %q", tc.wantSub, rec.Header().Get("X-Subject"))
			}
		})
	}
}

func TestJWTValidationFailures(t *testing.T) {
	const secret = "test-infraview-secret-key-at-least-32-chars"
	t.Setenv("AUTH_MODE", "jwt")
	t.Setenv("INFRAVIEW_JWT_SECRET", secret)

	expiredTok, _ := SignHS256JWT(secret, "alice", RoleApprover, time.Now().Add(-time.Minute))
	wrongSecretTok, _ := SignHS256JWT("wrong-secret", "alice", RoleApprover, time.Now().Add(time.Hour))
	badRoleTok, _ := SignHS256JWT(secret, "alice", "superadmin", time.Now().Add(time.Hour))
	noSubTok, _ := SignHS256JWT(secret, "", RoleApprover, time.Now().Add(time.Hour))
	algNoneTok := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." +
		base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"alice","role":"approver"}`)) + "."

	h := AuthenticateMiddleware()(RequireRole(RoleViewer)(http.HandlerFunc(okHandler)))

	cases := []struct {
		name   string
		header string
	}{
		{"missing header", ""},
		{"non-bearer", "Basic abc123"},
		{"malformed", "Bearer not.a.valid.jwt"},
		{"expired", "Bearer " + expiredTok},
		{"wrong secret", "Bearer " + wrongSecretTok},
		{"invalid role", "Bearer " + badRoleTok},
		{"missing sub", "Bearer " + noSubTok},
		{"alg none", "Bearer " + algNoneTok},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401 for %s, got %d (%s)", tc.name, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAuthenticateSessionCookie(t *testing.T) {
	const secret = "test-infraview-secret-key-at-least-32-chars"
	t.Setenv("AUTH_MODE", "jwt")
	t.Setenv("INFRAVIEW_JWT_SECRET", secret)

	tok, err := SignHS256JWT(secret, "cookie-user", RoleOperator, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("sign jwt: %v", err)
	}

	h := AuthenticateMiddleware()(RequireRole(RoleOperator)(http.HandlerFunc(okHandler)))

	t.Run("valid infraview_session cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/stacks", nil)
		req.AddCookie(&http.Cookie{Name: "infraview_session", Value: tok})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-Subject") != "cookie-user" || rec.Header().Get("X-Role") != RoleOperator {
			t.Fatalf("unexpected principal: sub=%q role=%q", rec.Header().Get("X-Subject"), rec.Header().Get("X-Role"))
		}
	})

	t.Run("empty infraview_session cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/stacks", nil)
		req.AddCookie(&http.Cookie{Name: "infraview_session", Value: "   "})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d (%s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("invalid infraview_session cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/stacks", nil)
		req.AddCookie(&http.Cookie{Name: "infraview_session", Value: "not.a.valid.jwt"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d (%s)", rec.Code, rec.Body.String())
		}
	})
}
