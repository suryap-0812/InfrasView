package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
	"github.com/infraview/cloud-platform/services/control-plane/internal/auth"
	"github.com/infraview/cloud-platform/services/control-plane/internal/crypto"
	"github.com/infraview/cloud-platform/services/control-plane/internal/store"
)

type saveStackReq struct {
	AccountID string                `json:"account_id"`
	Spec      cloudschema.InfraSpec `json:"spec"`
}

func (s *Server) handleSaveStack(w http.ResponseWriter, r *http.Request) {
	var req saveStackReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AccountID == "" {
		writeError(w, http.StatusBadRequest, "account_id is required")
		return
	}
	if err := cloudschema.ValidateInfraSpec(&req.Spec); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	st, err := s.store.UpsertStack(r.Context(), req.AccountID, req.Spec)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleListStacks(w http.ResponseWriter, r *http.Request) {
	stacks, err := s.store.ListStacks(r.Context(), r.URL.Query().Get("account_id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stacks": stacks})
}

func (s *Server) handleCompileSpec(w http.ResponseWriter, r *http.Request) {
	var spec cloudschema.InfraSpec
	if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
		writeError(w, http.StatusBadRequest, "invalid InfraSpec JSON")
		return
	}
	hcl, err := s.infra.CompileHCL(&spec)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"hcl": hcl})
}

func (s *Server) handlePlanStack(w http.ResponseWriter, r *http.Request) {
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

	opaReport, err := s.infra.EvaluateOPA(r.Context(), &st.Spec)
	if err != nil {
		writeError(w, http.StatusBadGateway, "OPA evaluation failed: "+err.Error())
		return
	}

	trivyReport, trivyErr := s.infra.ScanTrivy(r.Context(), hcl)
	trivyMap := map[string]any{}
	trivyPassed := false
	if trivyErr != nil {
		trivyMap = map[string]any{
			"passed":         false,
			"engine":         "trivy-error",
			"findings_count": 0,
			"findings":       []any{},
			"note":           "Trivy scan failed; blocking deployment by fail-closed policy",
		}
	} else if trivyReport != nil {
		trivyPassed = trivyReport.Passed
		trivyMap = map[string]any{
			"passed":         trivyReport.Passed,
			"engine":         trivyReport.Engine,
			"findings_count": trivyReport.FindingsCount,
			"findings":       trivyReport.Findings,
		}
		if trivyReport.Note != "" {
			trivyMap["note"] = trivyReport.Note
		}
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
	planRole := acc.ReadRoleARN
	if acc.WriteRoleARN != nil && *acc.WriteRoleARN != "" {
		planRole = *acc.WriteRoleARN
	}
	awsEnv, stsErr := s.discovery.AssumeRoleEnv(r.Context(), planRole, extID, st.Region)

	var planOut string
	var binaryFound bool
	status := "awaiting_approval"
	var errMsg *string

	if !opaReport.Passed || !trivyPassed {
		status = "policy_failed"
	} else if stsErr != nil {
		status = "failed"
		msg := stsErr.Error()
		errMsg = &msg
	} else {
		res, planErr := s.infra.RunPlan(r.Context(), st.ID, hcl, awsEnv)
		if res != nil {
			binaryFound = res.BinaryFound
			planOut = res.Output
		}
		if planErr != nil {
			status = "failed"
			msg := planErr.Error()
			if planOut != "" {
				msg = planOut
			}
			errMsg = &msg
		}
	}

	wfRes := s.wf.DispatchDeployment(r.Context(), st.ID, "plan")
	wfID := wfRes.WorkflowID
	planSummary := map[string]any{
		"hcl":          hcl,
		"binary_found": binaryFound,
		"output":       planOut,
	}
	opaMap := map[string]any{
		"passed":     opaReport.Passed,
		"violations": opaReport.Violations,
		"engine":     opaReport.Engine,
	}

	dep, err := s.store.CreateDeployment(r.Context(), st.ID, wfID, "plan", status, planSummary, opaMap, trivyMap, errMsg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	decision := "allowed"
	if !opaReport.Passed {
		decision = "denied"
	}
	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: middleware.GetReqID(r.Context()),
		ActorType:     "user",
		ActorID:       auth.ActorIDFromContext(r.Context()),
		Action:        "stack.plan",
		TargetType:    "stack",
		TargetID:      st.ID,
		Decision:      decision,
		Details:       map[string]any{"deployment_id": dep.ID, "opa_passed": opaReport.Passed, "trivy_passed": trivyPassed},
	})
	s.hub.Broadcast("deployment.updated", dep)

	writeJSON(w, http.StatusOK, dep)
}

func (s *Server) handlePolicyCheckStack(w http.ResponseWriter, r *http.Request) {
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
	opaReport, err := s.infra.EvaluateOPA(r.Context(), &st.Spec)
	if err != nil {
		writeSafeError(w, r, http.StatusBadGateway, "OPA evaluation failed", err)
		return
	}
	trivyReport, trivyErr := s.infra.ScanTrivy(r.Context(), hcl)
	trivyPassed := trivyErr == nil && trivyReport != nil && trivyReport.Passed
	passed := opaReport.Passed && trivyPassed
	writeJSON(w, http.StatusOK, map[string]any{
		"passed": passed,
		"opa":    opaReport,
		"trivy":  trivyReport,
	})
}

func (s *Server) handleListDeployments(w http.ResponseWriter, r *http.Request) {
	stackID := chi.URLParam(r, "id")
	deps, err := s.store.ListDeployments(r.Context(), stackID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deployments": deps})
}

func (s *Server) handleApproveDeployment(w http.ResponseWriter, r *http.Request) {
	depID := chi.URLParam(r, "id")
	approver := auth.ActorIDFromContext(r.Context())

	existing, err := s.store.GetDeployment(r.Context(), depID)
	if err != nil {
		writeError(w, http.StatusNotFound, "deployment not found")
		return
	}
	st, err := s.store.GetStack(r.Context(), existing.StackID)
	if err != nil {
		writeError(w, http.StatusNotFound, "stack not found")
		return
	}
	acc, err := s.store.GetAccount(r.Context(), st.AccountID)
	if err != nil {
		writeError(w, http.StatusNotFound, "account not found")
		return
	}
	if acc.WriteRoleARN == nil || *acc.WriteRoleARN == "" {
		writeError(w, http.StatusBadRequest, "write_role_arn (InfraViewProvisionRole) is not configured for this account")
		return
	}
	extID, err := crypto.DecryptSecret(acc.ExternalIDEncrypted)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to decrypt external id")
		return
	}
	awsEnv, err := s.discovery.AssumeRoleEnv(r.Context(), *acc.WriteRoleARN, extID, st.Region)
	if err != nil {
		writeError(w, http.StatusBadGateway, "failed to assume provision role: "+err.Error())
		return
	}

	dep, err := s.store.UpdateDeploymentStatus(r.Context(), depID, "approved", &approver, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	res, applyErr := s.infra.RunApply(r.Context(), dep.StackID, awsEnv)
	if applyErr != nil {
		msg := applyErr.Error()
		if res != nil && res.Output != "" {
			msg = res.Output
		}
		dep, _ = s.store.UpdateDeploymentStatus(r.Context(), depID, "failed", nil, &msg)
	} else {
		dep, _ = s.store.UpdateDeploymentStatus(r.Context(), depID, "succeeded", nil, nil)
		_ = s.store.UpdateStackStatus(r.Context(), st.ID, "deployed")
	}

	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: middleware.GetReqID(r.Context()),
		ActorType:     "user",
		ActorID:       approver,
		Action:        "deployment.approve_and_apply",
		TargetType:    "deployment",
		TargetID:      depID,
		Decision:      "allowed",
		Details:       map[string]any{"status": dep.Status},
	})
	s.hub.Broadcast("deployment.updated", dep)
	writeJSON(w, http.StatusOK, dep)
}

func (s *Server) handleRejectDeployment(w http.ResponseWriter, r *http.Request) {
	depID := chi.URLParam(r, "id")
	dep, err := s.store.UpdateDeploymentStatus(r.Context(), depID, "rejected", nil, nil)
	if err != nil {
		writeError(w, http.StatusNotFound, "deployment not found")
		return
	}
	_ = s.store.WriteAuditLog(r.Context(), store.AuditLogEntry{
		CorrelationID: middleware.GetReqID(r.Context()),
		ActorType:     "user",
		ActorID:       auth.ActorIDFromContext(r.Context()),
		Action:        "deployment.reject",
		TargetType:    "deployment",
		TargetID:      depID,
		Decision:      "denied",
	})
	s.hub.Broadcast("deployment.updated", dep)
	writeJSON(w, http.StatusOK, dep)
}
