package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	RoleViewer   = "viewer"
	RoleOperator = "operator"
	RoleApprover = "approver"
)

type Principal struct {
	Subject string `json:"sub"`
	Role    string `json:"role"`
}

type contextKey string

const principalContextKey contextKey = "infraview_principal"

// WithPrincipal attaches an authenticated Principal to the request context.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalContextKey, p)
}

// FromContext extracts the authenticated Principal from context, if present.
func FromContext(ctx context.Context) (Principal, bool) {
	if ctx == nil {
		return Principal{}, false
	}
	p, ok := ctx.Value(principalContextKey).(Principal)
	return p, ok
}

// ActorIDFromContext returns the authenticated subject or "local-admin" as fallback.
func ActorIDFromContext(ctx context.Context) string {
	if p, ok := FromContext(ctx); ok && p.Subject != "" {
		return p.Subject
	}
	return "local-admin"
}

// RoleRank returns the privilege rank of a role (0 if unknown).
func RoleRank(role string) int {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleViewer:
		return 1
	case RoleOperator:
		return 2
	case RoleApprover:
		return 3
	default:
		return 0
	}
}

// HasRole returns true if role meets or exceeds minRole.
func HasRole(role, minRole string) bool {
	minRank := RoleRank(minRole)
	if minRank == 0 {
		return false
	}
	return RoleRank(role) >= minRank
}

// AuthenticateMiddleware authenticates incoming requests according to AUTH_MODE:
// - "jwt" (default, fail-closed): validates HMAC-SHA256 Bearer JWT using INFRAVIEW_JWT_SECRET,
//   or internal service token via X-InfraView-Service-Token, or one-time WS ticket.
// - "local": explicit opt-in for local dev only; attaches local-admin with approver role.
func AuthenticateMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mode := strings.ToLower(strings.TrimSpace(os.Getenv("AUTH_MODE")))
			if mode == "" {
				mode = "jwt"
			}
			if mode == "local" {
				ctx := WithPrincipal(r.Context(), Principal{
					Subject: "local-admin",
					Role:    RoleApprover,
				})
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			if mode != "jwt" {
				writeAuthError(w, http.StatusInternalServerError, "unsupported AUTH_MODE")
				return
			}

			// Internal service-to-service authentication (e.g., workflow-engine, ai-engine)
			if svcTok := strings.TrimSpace(r.Header.Get("X-InfraView-Service-Token")); svcTok != "" {
				expected := os.Getenv("INFRAVIEW_SERVICE_TOKEN")
				if expected != "" && hmac.Equal([]byte(svcTok), []byte(expected)) {
					next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), Principal{
						Subject: "internal-service",
						Role:    RoleApprover,
					})))
					return
				}
				writeAuthError(w, http.StatusUnauthorized, "invalid service token")
				return
			}

			// One-time WebSocket ticket (avoids putting JWTs in URL query strings)
			if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
				if ticket := strings.TrimSpace(r.URL.Query().Get("ticket")); ticket != "" {
					if p, ok := ConsumeWSTicket(ticket); ok {
						next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
						return
					}
					writeAuthError(w, http.StatusUnauthorized, "invalid or expired websocket ticket")
					return
				}
			}

			secret := os.Getenv("INFRAVIEW_JWT_SECRET")
			if len(secret) < 32 {
				writeAuthError(w, http.StatusInternalServerError, "INFRAVIEW_JWT_SECRET is not configured")
				return
			}

			token, err := extractBearerToken(r)
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, err.Error())
				return
			}

			principal, err := ValidateHS256JWT(token, secret, time.Now())
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, err.Error())
				return
			}

			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
		})
	}
}

// RequireRole enforces that the authenticated Principal has at least minRole.
func RequireRole(minRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := FromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			if !HasRole(p.Role, minRole) {
				writeAuthError(w, http.StatusForbidden, fmt.Sprintf("forbidden: requires %s role", minRole))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func extractBearerToken(r *http.Request) (string, error) {
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if authz == "" {
		if cookie, err := r.Cookie("infraview_session"); err == nil {
			if tok := strings.TrimSpace(cookie.Value); tok != "" {
				return tok, nil
			}
		}
		return "", errors.New("missing Authorization header")
	}
	parts := strings.SplitN(authz, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", errors.New("invalid Authorization header; expected Bearer token")
	}
	return strings.TrimSpace(parts[1]), nil
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ,omitempty"`
}

type jwtClaims struct {
	Sub  string `json:"sub"`
	Role string `json:"role"`
	Exp  int64  `json:"exp,omitempty"`
	Nbf  int64  `json:"nbf,omitempty"`
}

// ValidateHS256JWT verifies an HMAC-SHA256 JWT and extracts the Principal.
func ValidateHS256JWT(token, secret string, now time.Time) (Principal, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Principal{}, errors.New("malformed JWT")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Principal{}, errors.New("invalid JWT header encoding")
	}
	var hdr jwtHeader
	if err := json.Unmarshal(headerBytes, &hdr); err != nil {
		return Principal{}, errors.New("invalid JWT header JSON")
	}
	if hdr.Alg != "HS256" {
		return Principal{}, errors.New("unsupported JWT algorithm")
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Principal{}, errors.New("invalid JWT signature encoding")
	}
	if !hmac.Equal(sig, expectedSig) {
		return Principal{}, errors.New("invalid JWT signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Principal{}, errors.New("invalid JWT payload encoding")
	}
	var claims jwtClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return Principal{}, errors.New("invalid JWT payload JSON")
	}

	unixNow := now.Unix()
	if claims.Exp > 0 && unixNow >= claims.Exp {
		return Principal{}, errors.New("JWT expired")
	}
	if claims.Nbf > 0 && unixNow < claims.Nbf {
		return Principal{}, errors.New("JWT not yet valid")
	}
	if strings.TrimSpace(claims.Sub) == "" {
		return Principal{}, errors.New("missing sub claim")
	}
	if RoleRank(claims.Role) == 0 {
		return Principal{}, errors.New("invalid or missing role claim")
	}

	return Principal{
		Subject: claims.Sub,
		Role:    strings.ToLower(strings.TrimSpace(claims.Role)),
	}, nil
}

// SignHS256JWT creates a signed HMAC-SHA256 JWT (primarily for testing and local tooling).
func SignHS256JWT(secret, sub, role string, exp time.Time) (string, error) {
	hdrJSON, err := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", err
	}
	claims := jwtClaims{
		Sub:  sub,
		Role: role,
	}
	if !exp.IsZero() {
		claims.Exp = exp.Unix()
	}
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	signingInput := base64.RawURLEncoding.EncodeToString(hdrJSON) + "." + base64.RawURLEncoding.EncodeToString(payloadJSON)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig, nil
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
