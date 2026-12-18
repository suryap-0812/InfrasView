package store

import (
	"context"
	"encoding/json"
	"time"

	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
)

type Stack struct {
	ID          string               `json:"id"`
	AccountID   string               `json:"account_id"`
	Name        string               `json:"name"`
	Region      string               `json:"region"`
	SpecVersion string               `json:"spec_version"`
	Spec        cloudschema.InfraSpec `json:"spec"`
	Status      string               `json:"status"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

type Deployment struct {
	ID                 string         `json:"id"`
	StackID            string         `json:"stack_id"`
	TemporalWorkflowID string         `json:"temporal_workflow_id"`
	Action             string         `json:"action"`
	Status             string         `json:"status"`
	PlanSummary        map[string]any `json:"plan_summary"`
	OPAReport          map[string]any `json:"opa_report"`
	TrivyReport        map[string]any `json:"trivy_report"`
	ApprovedBy         *string        `json:"approved_by,omitempty"`
	ApprovedAt         *time.Time     `json:"approved_at,omitempty"`
	ErrorMessage       *string        `json:"error_message,omitempty"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

func (s *Store) UpsertStack(ctx context.Context, accountID string, spec cloudschema.InfraSpec) (*Stack, error) {
	specBytes, err := json.Marshal(spec)
	if err != nil {
		return nil, err
	}
	var st Stack
	var rawSpec []byte
	err = s.pool.QueryRow(ctx, `
		INSERT INTO stacks (account_id, name, region, spec_version, spec, status)
		VALUES ($1, $2, $3, COALESCE(NULLIF($4, ''), '1.0'), $5, 'draft')
		ON CONFLICT (account_id, name) DO UPDATE SET
			region = EXCLUDED.region,
			spec = EXCLUDED.spec,
			updated_at = NOW()
		RETURNING id, account_id, name, region, spec_version, spec, status, created_at, updated_at
	`, accountID, spec.Name, spec.Region, spec.SpecVersion, specBytes).Scan(
		&st.ID, &st.AccountID, &st.Name, &st.Region, &st.SpecVersion, &rawSpec, &st.Status, &st.CreatedAt, &st.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(rawSpec, &st.Spec)
	return &st, nil
}

func (s *Store) ListStacks(ctx context.Context, accountID string) ([]Stack, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, account_id, name, region, spec_version, spec, status, created_at, updated_at
		FROM stacks
		WHERE ($1 = '' OR account_id::text = $1)
		ORDER BY updated_at DESC
	`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Stack{}
	for rows.Next() {
		var st Stack
		var raw []byte
		if err := rows.Scan(&st.ID, &st.AccountID, &st.Name, &st.Region, &st.SpecVersion, &raw, &st.Status, &st.CreatedAt, &st.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &st.Spec)
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Store) GetStack(ctx context.Context, id string) (*Stack, error) {
	var st Stack
	var raw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, account_id, name, region, spec_version, spec, status, created_at, updated_at
		FROM stacks WHERE id = $1
	`, id).Scan(&st.ID, &st.AccountID, &st.Name, &st.Region, &st.SpecVersion, &raw, &st.Status, &st.CreatedAt, &st.UpdatedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(raw, &st.Spec)
	return &st, nil
}

func marshalJSONB(m map[string]any) []byte {
	if m == nil {
		return []byte("{}")
	}
	b, err := json.Marshal(m)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func (s *Store) CreateDeployment(ctx context.Context, stackID, wfID, action, status string, planSummary, opaReport, trivyReport map[string]any, errMsg *string) (*Deployment, error) {
	planBytes := marshalJSONB(planSummary)
	opaBytes := marshalJSONB(opaReport)
	trivyBytes := marshalJSONB(trivyReport)

	var d Deployment
	var pRaw, oRaw, tRaw []byte
	err := s.pool.QueryRow(ctx, `
		INSERT INTO deployments (stack_id, temporal_workflow_id, action, status, plan_summary, opa_report, trivy_report, error_message)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, stack_id, temporal_workflow_id, action, status, plan_summary, opa_report, trivy_report, approved_by, approved_at, error_message, created_at, updated_at
	`, stackID, wfID, action, status, planBytes, opaBytes, trivyBytes, errMsg).Scan(
		&d.ID, &d.StackID, &d.TemporalWorkflowID, &d.Action, &d.Status, &pRaw, &oRaw, &tRaw, &d.ApprovedBy, &d.ApprovedAt, &d.ErrorMessage, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(pRaw, &d.PlanSummary)
	_ = json.Unmarshal(oRaw, &d.OPAReport)
	_ = json.Unmarshal(tRaw, &d.TrivyReport)
	return &d, nil
}

func (s *Store) UpdateDeploymentStatus(ctx context.Context, id, status string, approvedBy *string, errMsg *string) (*Deployment, error) {
	var approvedAt *time.Time
	if approvedBy != nil {
		now := time.Now().UTC()
		approvedAt = &now
	}
	var d Deployment
	var pRaw, oRaw, tRaw []byte
	err := s.pool.QueryRow(ctx, `
		UPDATE deployments
		SET status = $2,
		    approved_by = COALESCE($3, approved_by),
		    approved_at = COALESCE($4, approved_at),
		    error_message = $5,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, stack_id, temporal_workflow_id, action, status, plan_summary, opa_report, trivy_report, approved_by, approved_at, error_message, created_at, updated_at
	`, id, status, approvedBy, approvedAt, errMsg).Scan(
		&d.ID, &d.StackID, &d.TemporalWorkflowID, &d.Action, &d.Status, &pRaw, &oRaw, &tRaw, &d.ApprovedBy, &d.ApprovedAt, &d.ErrorMessage, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(pRaw, &d.PlanSummary)
	_ = json.Unmarshal(oRaw, &d.OPAReport)
	_ = json.Unmarshal(tRaw, &d.TrivyReport)
	return &d, nil
}

func (s *Store) GetDeployment(ctx context.Context, id string) (*Deployment, error) {
	var d Deployment
	var pRaw, oRaw, tRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, stack_id, temporal_workflow_id, action, status, plan_summary, opa_report, trivy_report, approved_by, approved_at, error_message, created_at, updated_at
		FROM deployments WHERE id = $1
	`, id).Scan(&d.ID, &d.StackID, &d.TemporalWorkflowID, &d.Action, &d.Status, &pRaw, &oRaw, &tRaw, &d.ApprovedBy, &d.ApprovedAt, &d.ErrorMessage, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(pRaw, &d.PlanSummary)
	_ = json.Unmarshal(oRaw, &d.OPAReport)
	_ = json.Unmarshal(tRaw, &d.TrivyReport)
	return &d, nil
}

func (s *Store) UpdateStackStatus(ctx context.Context, id, status string) error {
	_, err := s.pool.Exec(ctx, `UPDATE stacks SET status = $2, updated_at = NOW() WHERE id = $1`, id, status)
	return err
}

func (s *Store) ListDeployments(ctx context.Context, stackID string) ([]Deployment, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, stack_id, temporal_workflow_id, action, status, plan_summary, opa_report, trivy_report, approved_by, approved_at, error_message, created_at, updated_at
		FROM deployments
		WHERE stack_id = $1
		ORDER BY created_at DESC
		LIMIT 25
	`, stackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Deployment{}
	for rows.Next() {
		var d Deployment
		var pRaw, oRaw, tRaw []byte
		if err := rows.Scan(&d.ID, &d.StackID, &d.TemporalWorkflowID, &d.Action, &d.Status, &pRaw, &oRaw, &tRaw, &d.ApprovedBy, &d.ApprovedAt, &d.ErrorMessage, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(pRaw, &d.PlanSummary)
		_ = json.Unmarshal(oRaw, &d.OPAReport)
		_ = json.Unmarshal(tRaw, &d.TrivyReport)
		out = append(out, d)
	}
	return out, rows.Err()
}
