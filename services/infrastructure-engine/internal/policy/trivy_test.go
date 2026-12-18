package policy

import (
	"context"
	"testing"
)

func TestParseTrivyOutput(t *testing.T) {
	sample := []byte(`{
		"Results": [
			{
				"Target": "main.tf",
				"Misconfigurations": [
					{
						"ID": "AVD-AWS-0104",
						"Title": "Security group rule allows egress to all",
						"Severity": "CRITICAL",
						"Resolution": "Restrict egress CIDR",
						"Status": "FAIL"
					},
					{
						"ID": "AVD-AWS-0001",
						"Title": "Passed check",
						"Severity": "LOW",
						"Status": "PASS"
					}
				]
			}
		]
	}`)

	report, err := parseTrivyOutput(sample, "trivy")
	if err != nil {
		t.Fatalf("parseTrivyOutput failed: %v", err)
	}
	if report.Passed {
		t.Fatalf("expected Passed=false when findings exist")
	}
	if report.Engine != "trivy" {
		t.Fatalf("expected engine=trivy, got %q", report.Engine)
	}
	if report.FindingsCount != 1 || len(report.Findings) != 1 {
		t.Fatalf("expected 1 finding, got count=%d len=%d", report.FindingsCount, len(report.Findings))
	}
	if report.Findings[0].ID != "AVD-AWS-0104" || report.Findings[0].Severity != "CRITICAL" {
		t.Fatalf("unexpected finding: %+v", report.Findings[0])
	}
}

func TestScanTrivyUnavailableFallback(t *testing.T) {
	// Empty PATH ensures neither trivy nor docker is found.
	t.Setenv("PATH", "")

	// Default: fail-closed when Trivy is unavailable
	report, err := ScanTrivy(context.Background(), `resource "aws_vpc" "main" { cidr_block = "10.0.0.0/16" }`)
	if err != nil {
		t.Fatalf("ScanTrivy returned unexpected error: %v", err)
	}
	if report.Passed {
		t.Fatalf("expected Passed=false (fail-closed) when Trivy is unavailable by default")
	}

	// Explicit opt-out: TRIVY_ENFORCE=false allows fallback to pass
	t.Setenv("TRIVY_ENFORCE", "false")
	reportOptOut, err := ScanTrivy(context.Background(), `resource "aws_vpc" "main" { cidr_block = "10.0.0.0/16" }`)
	if err != nil {
		t.Fatalf("ScanTrivy returned unexpected error: %v", err)
	}
	if !reportOptOut.Passed {
		t.Fatalf("expected Passed=true when TRIVY_ENFORCE=false")
	}
	if reportOptOut.Engine != "trivy-unavailable" {
		t.Fatalf("expected Engine=trivy-unavailable, got %q", reportOptOut.Engine)
	}
	if reportOptOut.FindingsCount != 0 || reportOptOut.Findings == nil || len(reportOptOut.Findings) != 0 {
		t.Fatalf("expected 0 non-nil findings, got count=%d findings=%v", reportOptOut.FindingsCount, reportOptOut.Findings)
	}
	if reportOptOut.Note == "" {
		t.Fatalf("expected non-empty Note explaining why Trivy was unavailable")
	}
}
