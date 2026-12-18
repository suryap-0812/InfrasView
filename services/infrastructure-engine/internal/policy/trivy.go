package policy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type TrivyFinding struct {
	ID         string `json:"id"`
	Severity   string `json:"severity"`
	Title      string `json:"title"`
	Resolution string `json:"resolution,omitempty"`
}

type TrivyReport struct {
	Passed        bool           `json:"passed"`
	Engine        string         `json:"engine"`
	FindingsCount int            `json:"findings_count"`
	Findings      []TrivyFinding `json:"findings"`
	Note          string         `json:"note,omitempty"`
}

type trivyJSONOutput struct {
	Results []struct {
		Target            string `json:"Target"`
		Misconfigurations []struct {
			ID         string `json:"ID"`
			AVDID      string `json:"AVDID"`
			Title      string `json:"Title"`
			Severity   string `json:"Severity"`
			Resolution string `json:"Resolution"`
			Status     string `json:"Status"`
		} `json:"Misconfigurations"`
	} `json:"Results"`
}

// ScanTrivy runs Trivy IaC config scanning on compiled HCL using the local `trivy`
// binary if available, falling back to `docker run aquasec/trivy:latest`, and
// returning a non-crashing trivy-unavailable report if neither is usable.
func ScanTrivy(ctx context.Context, hcl string) (*TrivyReport, error) {
	tmpDir, err := os.MkdirTemp("", "infraview-trivy-*")
	if err != nil {
		return unavailableReport(fmt.Sprintf("create temp dir: %v", err)), nil
	}
	defer os.RemoveAll(tmpDir)

	tfPath := filepath.Join(tmpDir, "main.tf")
	if err := os.WriteFile(tfPath, []byte(hcl), 0o600); err != nil {
		return unavailableReport(fmt.Sprintf("write main.tf: %v", err)), nil
	}

	var reasons []string

	if trivyBin, err := exec.LookPath("trivy"); err == nil {
		out, runErr := runCommand(ctx, trivyBin, "config", "--format", "json", "--quiet", tfPath)
		if runErr == nil {
			if report, parseErr := parseTrivyOutput(out, "trivy"); parseErr == nil {
				return report, nil
			} else {
				reasons = append(reasons, fmt.Sprintf("trivy parse error: %v", parseErr))
			}
		} else {
			reasons = append(reasons, fmt.Sprintf("trivy exec: %v", runErr))
		}
	} else {
		reasons = append(reasons, "trivy not on PATH")
	}

	if dockerBin, err := exec.LookPath("docker"); err == nil {
		mount := fmt.Sprintf("%s:/iac", tmpDir)
		trivyImage := os.Getenv("TRIVY_IMAGE")
		if trivyImage == "" {
			trivyImage = "aquasec/trivy:0.58.2"
		}
		out, runErr := runCommand(ctx, dockerBin, "run", "--rm", "-v", mount, trivyImage, "config", "--format", "json", "/iac/main.tf")
		if runErr == nil {
			if report, parseErr := parseTrivyOutput(out, "trivy"); parseErr == nil {
				return report, nil
			} else {
				reasons = append(reasons, fmt.Sprintf("docker trivy parse error: %v", parseErr))
			}
		} else {
			reasons = append(reasons, fmt.Sprintf("docker trivy exec: %v", runErr))
		}
	} else {
		reasons = append(reasons, "docker not on PATH")
	}

	return unavailableReport(strings.Join(reasons, "; ")), nil
}

func runCommand(ctx context.Context, bin string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("%w (%s)", err, msg)
		}
		return nil, err
	}
	return stdout.Bytes(), nil
}

func parseTrivyOutput(raw []byte, engine string) (*TrivyReport, error) {
	var parsed trivyJSONOutput
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}

	findings := []TrivyFinding{}
	for _, res := range parsed.Results {
		for _, m := range res.Misconfigurations {
			if m.Status != "" && !strings.EqualFold(m.Status, "FAIL") {
				continue
			}
			id := m.ID
			if id == "" {
				id = m.AVDID
			}
			findings = append(findings, TrivyFinding{
				ID:         id,
				Severity:   m.Severity,
				Title:      m.Title,
				Resolution: m.Resolution,
			})
		}
	}

	return &TrivyReport{
		Passed:        len(findings) == 0,
		Engine:        engine,
		FindingsCount: len(findings),
		Findings:      findings,
	}, nil
}

func unavailableReport(reason string) *TrivyReport {
	enforce := !strings.EqualFold(os.Getenv("TRIVY_ENFORCE"), "false")
	return &TrivyReport{
		Passed:        !enforce,
		Engine:        "trivy-unavailable",
		FindingsCount: 0,
		Findings:      []TrivyFinding{},
		Note:          fmt.Sprintf("Trivy scanner unavailable (%s)", reason),
	}
}
