package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/infraview/cloud-platform/services/control-plane/internal/store"
	"github.com/infraview/cloud-platform/services/control-plane/internal/ws"
)

func TestAnalyzeGraphFindings(t *testing.T) {
	graph := &store.GraphPayload{
		Nodes: []store.Resource{
			{
				ID:             "r1",
				ResourceType:   "aws_db_instance",
				Name:           "prod-db",
				Region:         "us-east-1",
				OwnershipState: "drifted",
				Attributes:     map[string]any{"publicly_accessible": true, "storage_encrypted": false},
			},
			{
				ID:             "r2",
				ResourceType:   "aws_instance",
				Name:           "idle-box",
				Region:         "us-east-1",
				Status:         "stopped",
				OwnershipState: "discovered",
				Attributes:     map[string]any{"public_ip": "1.2.3.4"},
			},
			{
				ID:             "r3",
				ResourceType:   "aws_security_group",
				Name:           "orphan-sg",
				Region:         "us-east-1",
				OwnershipState: "discovered",
			},
		},
		Edges: []store.ResourceEdge{},
	}

	report := AnalyzeGraphFindings(graph)
	if report.Summary.Total != 6 {
		t.Fatalf("expected 6 findings (drift, public rds, unencrypted rds, ec2 public ip, stopped ec2, orphan sg), got %d", report.Summary.Total)
	}
	if report.Summary.High != 2 {
		t.Errorf("expected 2 high findings, got %d", report.Summary.High)
	}
	if report.Summary.Medium != 2 {
		t.Errorf("expected 2 medium findings, got %d", report.Summary.Medium)
	}
	if report.Summary.Low != 1 || report.Summary.Info != 1 {
		t.Errorf("expected 1 low and 1 info finding, got low=%d info=%d", report.Summary.Low, report.Summary.Info)
	}
}

func TestHandleMetricsPrometheusFormat(t *testing.T) {
	t.Setenv("AUTH_MODE", "local")
	router := NewRouter(nil, nil, nil, ws.NewHub())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/metrics", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/plain") {
		t.Errorf("expected text/plain content type, got %q", ct)
	}
	body := rec.Body.String()
	for _, metric := range []string{
		"infraview_http_requests_total",
		"infraview_drift_checks_total",
		"infraview_accounts_total",
		"infraview_resources_total",
		"infraview_stacks_total",
		"go_goroutines",
	} {
		if !strings.Contains(body, metric) {
			t.Errorf("expected Prometheus metric %q in /metrics output", metric)
		}
	}
}
