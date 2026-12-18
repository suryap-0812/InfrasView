package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var validStackID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

type RunResult struct {
	BinaryFound bool   `json:"binary_found"`
	BinaryName  string `json:"binary_name,omitempty"`
	Output      string `json:"output"`
	Succeeded   bool   `json:"succeeded"`
}

func findIaCBinary() (string, bool) {
	for _, bin := range []string{"tofu", "terraform"} {
		if p, err := exec.LookPath(bin); err == nil {
			return p, true
		}
	}
	return "", false
}

func workspaceDir(stackID string) (string, error) {
	if !validStackID.MatchString(stackID) {
		return "", fmt.Errorf("invalid stackID %q", stackID)
	}
	base, err := filepath.Abs(".infraview-workspaces")
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, stackID)
	rel, err := filepath.Rel(base, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("workspace path escapes base directory")
	}
	return dir, nil
}

// allowedSubprocessEnv constructs a minimal allowlisted environment so Control Plane
// secrets (INFRAVIEW_MASTER_KEY, INFRAVIEW_JWT_SECRET, DATABASE_URL) are never leaked to OpenTofu.
func allowedSubprocessEnv(extraEnv []string) []string {
	allow := []string{
		"PATH", "HOME", "USERPROFILE", "TEMP", "TMP", "TMPDIR",
		"SystemRoot", "COMSPEC", "APPDATA", "LOCALAPPDATA",
		"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy",
	}
	env := make([]string, 0, len(allow)+len(extraEnv))
	for _, k := range allow {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return append(env, extraEnv...)
}

// RunPlan writes main.tf to an isolated stack workspace and runs init + plan if tofu/terraform is installed.
func RunPlan(ctx context.Context, stackID, hcl string, env []string) (*RunResult, error) {
	bin, ok := findIaCBinary()
	if !ok {
		return &RunResult{
			BinaryFound: false,
			Output:      "OpenTofu (tofu) is not installed on PATH; HCL compiled and OPA policy checked.",
			Succeeded:   true,
		}, nil
	}

	dir, err := workspaceDir(stackID)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(hcl), 0o600); err != nil {
		return nil, err
	}

	if out, err := runCmd(ctx, dir, env, bin, "init", "-input=false", "-no-color"); err != nil {
		return &RunResult{BinaryFound: true, BinaryName: filepath.Base(bin), Output: out, Succeeded: false}, err
	}

	out, err := runCmd(ctx, dir, env, bin, "plan", "-input=false", "-no-color", "-out=tfplan")
	return &RunResult{
		BinaryFound: true,
		BinaryName:  filepath.Base(bin),
		Output:      out,
		Succeeded:   err == nil,
	}, err
}

// RunApply executes `tofu apply -auto-approve tfplan` in the stack workspace.
func RunApply(ctx context.Context, stackID string, env []string) (*RunResult, error) {
	bin, ok := findIaCBinary()
	if !ok {
		return nil, fmt.Errorf("OpenTofu (tofu) binary not found on PATH")
	}
	dir, err := workspaceDir(stackID)
	if err != nil {
		return nil, err
	}
	out, err := runCmd(ctx, dir, env, bin, "apply", "-input=false", "-no-color", "-auto-approve", "tfplan")
	return &RunResult{
		BinaryFound: true,
		BinaryName:  filepath.Base(bin),
		Output:      out,
		Succeeded:   err == nil,
	}, err
}

func runCmd(ctx context.Context, dir string, extraEnv []string, bin string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = allowedSubprocessEnv(extraEnv)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}
