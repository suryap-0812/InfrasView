package policy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type Report struct {
	Passed     bool     `json:"passed"`
	Violations []string `json:"violations"`
	Engine     string   `json:"engine"`
}

// EvaluateOPA sends plan-shaped JSON to OPA /v1/data/infraview/baseline/deny.
func EvaluateOPA(ctx context.Context, planInput map[string]any) (*Report, error) {
	opaURL := os.Getenv("OPA_URL")
	if opaURL == "" {
		opaURL = "http://localhost:8181"
	}

	body, err := json.Marshal(map[string]any{"input": planInput})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		opaURL+"/v1/data/infraview/baseline/deny",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("opa request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("opa returned HTTP %d", resp.StatusCode)
	}

	var out struct {
		Result []string `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode opa response: %w", err)
	}
	if out.Result == nil {
		out.Result = []string{}
	}

	return &Report{
		Passed:     len(out.Result) == 0,
		Violations: out.Result,
		Engine:     "opa",
	}, nil
}
