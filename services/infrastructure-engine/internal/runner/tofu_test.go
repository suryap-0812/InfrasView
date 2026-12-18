package runner

import (
	"strings"
	"testing"
)

func TestWorkspaceDirRejectsTraversal(t *testing.T) {
	badIDs := []string{"", "../etc", "..\\windows", "stack/sub", "bad id", "a..b"}
	for _, id := range badIDs {
		if _, err := workspaceDir(id); err == nil {
			t.Fatalf("expected workspaceDir(%q) to fail", id)
		}
	}
	if _, err := workspaceDir("stack-123_abc"); err != nil {
		t.Fatalf("expected valid stackID to succeed: %v", err)
	}
}

func TestAllowedSubprocessEnvStripsSecrets(t *testing.T) {
	t.Setenv("INFRAVIEW_MASTER_KEY", "super-secret-master-key")
	t.Setenv("INFRAVIEW_JWT_SECRET", "super-secret-jwt-key")
	t.Setenv("DATABASE_URL", "postgres://user:pass@host/db")

	env := allowedSubprocessEnv([]string{"AWS_REGION=us-east-1"})
	joined := strings.Join(env, "\n")

	for _, forbidden := range []string{"INFRAVIEW_MASTER_KEY", "INFRAVIEW_JWT_SECRET", "DATABASE_URL"} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("subprocess env leaked %s", forbidden)
		}
	}
	if !strings.Contains(joined, "AWS_REGION=us-east-1") {
		t.Fatal("expected extraEnv AWS_REGION to be preserved")
	}
}
