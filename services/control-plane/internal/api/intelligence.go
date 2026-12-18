package api

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/infraview/cloud-platform/services/control-plane/internal/auth"
	"github.com/infraview/cloud-platform/services/control-plane/internal/crypto"
	"github.com/infraview/cloud-platform/services/control-plane/internal/store"
)

type Finding struct {
	ID             string `json:"id"`
	Category       string `json:"category"` // security | cost | unused | drift
	Severity       string `json:"severity"` // high | medium | low | info
	Title          string `json:"title"`
	ResourceID     string `json:"resource_id,omitempty"`
	ResourceName   string `json:"resource_name,omitempty"`
	ResourceType   string `json:"resource_type,omitempty"`
	Region         string `json:"region,omitempty"`
	Recommendation string `json:"recommendation"`
}

type FindingsSummary struct {
	High   int `json:"high"`
	Medium int `json:"medium"`
	Low    int `json:"low"`
	Info   int `json:"info"`
	Total  int `json:"total"`
}

type IntelligenceReport struct {
	Findings []Finding       `json:"findings"`
	Summary  FindingsSummary `json:"summary"`
}

// AnalyzeGraphFindings evaluates security, unused/cost, and drift findings from discovered graph state.
func AnalyzeGraphFindings(graph *store.GraphPayload) IntelligenceReport {
	findings := []Finding{}
	if graph == nil {
		return IntelligenceReport{Findings: findings}
	}

	connected := make(map[string]struct{}, len(graph.Edges)*2)
	for _, e := range graph.Edges {
		connected[e.SourceID] = struct{}{}
		connected[e.TargetID] = struct{}{}
	}

	add := func(f Finding) {
		findings = append(findings, f)
	}

	for _, n := range graph.Nodes {
		attrs := n.Attributes
		if attrs == nil {
			attrs = map[string]any{}
		}

		if n.OwnershipState == "drifted" {
			add(Finding{
				ID:             "drift-" + n.ID,
				Category:       "drift",
				Severity:       "high",
				Title:          fmt.Sprintf("Configuration drift detected: %s", n.Name),
				ResourceID:     n.ID,
				ResourceName:   n.Name,
				ResourceType:   n.ResourceType,
				Region:         n.Region,
				Recommendation: "Run a stack drift check and reconcile OpenTofu state or update the InfraSpec.",
			})
		}

		switch n.ResourceType {
		case "aws_db_instance":
			if pub, _ := attrs["publicly_accessible"].(bool); pub {
				add(Finding{
					ID:             "sec-rds-public-" + n.ID,
					Category:       "security",
					Severity:       "high",
					Title:          fmt.Sprintf("Publicly accessible RDS instance: %s", n.Name),
					ResourceID:     n.ID,
					ResourceName:   n.Name,
					ResourceType:   n.ResourceType,
					Region:         n.Region,
					Recommendation: "Disable publicly_accessible and move the database into private subnets.",
				})
			}
			if enc, ok := attrs["storage_encrypted"].(bool); ok && !enc {
				add(Finding{
					ID:             "sec-rds-enc-" + n.ID,
					Category:       "security",
					Severity:       "medium",
					Title:          fmt.Sprintf("Unencrypted RDS storage: %s", n.Name),
					ResourceID:     n.ID,
					ResourceName:   n.Name,
					ResourceType:   n.ResourceType,
					Region:         n.Region,
					Recommendation: "Enable KMS storage encryption for RDS data at rest.",
				})
			}
		case "aws_instance":
			if pubIP, _ := attrs["public_ip"].(string); pubIP != "" {
				add(Finding{
					ID:             "sec-ec2-pub-" + n.ID,
					Category:       "security",
					Severity:       "info",
					Title:          fmt.Sprintf("EC2 instance has public IP (%s): %s", pubIP, n.Name),
					ResourceID:     n.ID,
					ResourceName:   n.Name,
					ResourceType:   n.ResourceType,
					Region:         n.Region,
					Recommendation: "Verify security group rules restrict inbound SSH/RDP and expose only required ports.",
				})
			}
			if strings.EqualFold(n.Status, "stopped") {
				add(Finding{
					ID:             "cost-ec2-stopped-" + n.ID,
					Category:       "cost",
					Severity:       "medium",
					Title:          fmt.Sprintf("Stopped EC2 instance incurring EBS cost: %s", n.Name),
					ResourceID:     n.ID,
					ResourceName:   n.Name,
					ResourceType:   n.ResourceType,
					Region:         n.Region,
					Recommendation: "Terminate unused stopped instances or snapshot and delete attached EBS volumes.",
				})
			}
		case "aws_security_group":
			if _, ok := connected[n.ID]; !ok {
				add(Finding{
					ID:             "unused-sg-" + n.ID,
					Category:       "unused",
					Severity:       "low",
					Title:          fmt.Sprintf("Unattached Security Group: %s", n.Name),
					ResourceID:     n.ID,
					ResourceName:   n.Name,
					ResourceType:   n.ResourceType,
					Region:         n.Region,
					Recommendation: "Review and delete unused security groups to reduce policy sprawl.",
				})
			}
		}
	}

	var summary FindingsSummary
	for _, f := range findings {
		switch f.Severity {
		case "high":
			summary.High++
		case "medium":
			summary.Medium++
		case "low":
			summary.Low++
		default:
			summary.Info++
		}
	}
	summary.Total = len(findings)

	return IntelligenceReport{
		Findings: findings,
		Summary:  summary,
	}
}

func (s *Server) handleGetResourceMetrics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res, err := s.store.GetResourceDetail(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	acc, err := s.store.GetAccount(r.Context(), res.AccountID)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}
	extID, err := crypto.DecryptSecret(acc.ExternalIDEncrypted)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to decrypt external id")
		return
	}

	metrics, err := s.discovery.GetResourceMetrics(r.Context(), acc.ReadRoleARN, extID, res.Region, res.ResourceType, res.NativeID)
	if err != nil {
		writeError(w, http.StatusBadGateway, "cloudwatch metrics failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, metrics)
}

func (s *Server) handleGetResourceHistory(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res, err := s.store.GetResourceDetail(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	acc, err := s.store.GetAccount(r.Context(), res.AccountID)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}
	extID, err := crypto.DecryptSecret(acc.ExternalIDEncrypted)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to decrypt external id")
		return
	}

	limit := 25
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	events, err := s.discovery.LookupResourceHistory(r.Context(), acc.ReadRoleARN, extID, res.Region, res.NativeID, limit)
	if err != nil {
		writeError(w, http.StatusBadGateway, "cloudtrail lookup failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"resource_id": id,
		"native_id":   res.NativeID,
		"events":      events,
	})
}

func (s *Server) handleGetAccountCost(w http.ResponseWriter, r *http.Request) {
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

	days := 30
	if rawDays := r.URL.Query().Get("days"); rawDays != "" {
		if parsed, err := strconv.Atoi(rawDays); err == nil && parsed > 0 {
			days = parsed
		}
	}

	cost, err := s.discovery.GetAccountCost(r.Context(), acc.ReadRoleARN, extID, days)
	if err != nil {
		writeError(w, http.StatusBadGateway, "cost explorer failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cost)
}

func (s *Server) handleGetIntelligenceFindings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	graph, err := s.store.GetGraph(r.Context(), q.Get("account_id"), q.Get("region"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	report := AnalyzeGraphFindings(graph)
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleCheckStackDrift(w http.ResponseWriter, r *http.Request) {
	stackID := chi.URLParam(r, "id")
	st, err := s.store.GetStack(r.Context(), stackID)
	if err != nil {
		writeError(w, http.StatusNotFound, "stack not found")
		return
	}

	hcl, err := s.infra.CompileHCL(&st.Spec)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	acc, err := s.store.GetAccount(r.Context(), st.AccountID)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}
	extID, err := crypto.DecryptSecret(acc.ExternalIDEncrypted)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to decrypt external id")
		return
	}

	driftStatus := "in_sync"
	planOutput := ""
	binaryFound := false

	awsEnv, stsErr := s.discovery.AssumeRoleEnv(r.Context(), acc.ReadRoleARN, extID, st.Region)
	if stsErr != nil {
		driftStatus = "error"
		planOutput = stsErr.Error()
	} else {
		res, planErr := s.infra.RunPlan(r.Context(), st.ID, hcl, awsEnv)
		if res != nil {
			binaryFound = res.BinaryFound
			planOutput = res.Output
		}
		if planErr != nil {
			driftStatus = "error"
			if planOutput == "" {
				planOutput = planErr.Error()
			}
		} else if strings.Contains(planOutput, "Plan:") && !strings.Contains(planOutput, "No changes.") {
			driftStatus = "drifted"
		}
	}

	driftedResources, _ := s.store.ListResources(r.Context(), store.ResourceFilter{
		AccountID:      st.AccountID,
		OwnershipState: "drifted",
	})
	if driftedResources == nil {
		driftedResources = []store.Resource{}
	}
	if len(driftedResources) > 0 && driftStatus == "in_sync" {
		driftStatus = "drifted"
	}

	s.driftChecksTotal.Add(1)

	decision := "allowed"
	if driftStatus == "error" {
		decision = "denied"
	}
	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: middleware.GetReqID(r.Context()),
		ActorType:     "user",
		ActorID:       auth.ActorIDFromContext(r.Context()),
		Action:        "stack.drift_check",
		TargetType:    "stack",
		TargetID:      st.ID,
		Decision:      decision,
		Details: map[string]any{
			"status":            driftStatus,
			"drifted_resources": len(driftedResources),
		},
	})

	payload := map[string]any{
		"stack_id":          st.ID,
		"stack_name":        st.Name,
		"status":            driftStatus,
		"binary_found":      binaryFound,
		"output":            planOutput,
		"drifted_resources": driftedResources,
		"checked_at":        time.Now().UTC(),
	}
	s.hub.Broadcast("stack.drift", payload)
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	var accountsTotal, resourcesTotal, driftedTotal, stacksTotal int
	if s.store != nil {
		if accs, err := s.store.ListAccounts(r.Context()); err == nil {
			accountsTotal = len(accs)
		}
		if res, err := s.store.ListResources(r.Context(), store.ResourceFilter{}); err == nil {
			resourcesTotal = len(res)
			for _, item := range res {
				if item.OwnershipState == "drifted" {
					driftedTotal++
				}
			}
		}
		if stacks, err := s.store.ListStacks(r.Context(), ""); err == nil {
			stacksTotal = len(stacks)
		}
	}

	var b strings.Builder
	b.WriteString("# HELP infraview_http_requests_total Total HTTP requests handled by control-plane.\n")
	b.WriteString("# TYPE infraview_http_requests_total counter\n")
	b.WriteString(fmt.Sprintf("infraview_http_requests_total %d\n", s.httpRequestsTotal.Load()))

	b.WriteString("# HELP infraview_drift_checks_total Total stack drift checks executed.\n")
	b.WriteString("# TYPE infraview_drift_checks_total counter\n")
	b.WriteString(fmt.Sprintf("infraview_drift_checks_total %d\n", s.driftChecksTotal.Load()))

	b.WriteString("# HELP infraview_accounts_total Number of connected AWS accounts.\n")
	b.WriteString("# TYPE infraview_accounts_total gauge\n")
	b.WriteString(fmt.Sprintf("infraview_accounts_total %d\n", accountsTotal))

	b.WriteString("# HELP infraview_resources_total Number of active discovered AWS resources.\n")
	b.WriteString("# TYPE infraview_resources_total gauge\n")
	b.WriteString(fmt.Sprintf("infraview_resources_total %d\n", resourcesTotal))

	b.WriteString("# HELP infraview_drifted_resources_total Number of drifted AWS resources.\n")
	b.WriteString("# TYPE infraview_drifted_resources_total gauge\n")
	b.WriteString(fmt.Sprintf("infraview_drifted_resources_total %d\n", driftedTotal))

	b.WriteString("# HELP infraview_stacks_total Number of InfraSpec stacks.\n")
	b.WriteString("# TYPE infraview_stacks_total gauge\n")
	b.WriteString(fmt.Sprintf("infraview_stacks_total %d\n", stacksTotal))

	b.WriteString("# HELP go_goroutines Number of goroutines that currently exist.\n")
	b.WriteString("# TYPE go_goroutines gauge\n")
	b.WriteString(fmt.Sprintf("go_goroutines %d\n", runtime.NumGoroutine()))

	b.WriteString("# HELP go_memstats_alloc_bytes Number of bytes allocated and still in use.\n")
	b.WriteString("# TYPE go_memstats_alloc_bytes gauge\n")
	b.WriteString(fmt.Sprintf("go_memstats_alloc_bytes %d\n", mem.Alloc))

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}
