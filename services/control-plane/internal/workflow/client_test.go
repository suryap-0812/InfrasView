package workflow

import (
	"context"
	"net"
	"testing"
)

func TestDispatchDisabledByDefault(t *testing.T) {
	t.Setenv("TEMPORAL_ENABLED", "")
	t.Setenv("TEMPORAL_ADDRESS", "")

	c := NewClientFromEnv()
	if c.Enabled() {
		t.Fatal("expected temporal client to be disabled by default")
	}
	if c.Address() != "localhost:7233" {
		t.Fatalf("expected default address localhost:7233, got %q", c.Address())
	}

	res := c.DispatchDiscoverySync(context.Background(), "acc-1234567890")
	if res.Dispatched {
		t.Fatal("expected Dispatched=false when TEMPORAL_ENABLED is unset")
	}
	if res.Workflow != "DiscoverySyncWorkflow" || res.WorkflowID == "" {
		t.Fatalf("unexpected dispatch result: %+v", res)
	}
}

func TestDispatchFallbackWhenUnreachable(t *testing.T) {
	t.Setenv("TEMPORAL_ENABLED", "true")
	// Use an ephemeral port that is closed immediately.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	t.Setenv("TEMPORAL_ADDRESS", addr)
	c := NewClientFromEnv()
	if !c.Enabled() {
		t.Fatal("expected client enabled")
	}

	res := c.DispatchDeployment(context.Background(), "stack-1234", "plan")
	if res.Dispatched {
		t.Fatalf("expected fallback Dispatched=false when temporal is unreachable, got %+v", res)
	}
	if res.Workflow != "DeploymentWorkflow" {
		t.Fatalf("expected DeploymentWorkflow, got %q", res.Workflow)
	}
}

func TestDispatchWhenReachable(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()

	t.Setenv("TEMPORAL_ENABLED", "true")
	t.Setenv("TEMPORAL_ADDRESS", ln.Addr().String())

	c := NewClientFromEnv()
	res := c.DispatchDeployment(context.Background(), "stack-9999", "plan")
	if !res.Dispatched {
		t.Fatalf("expected Dispatched=true when temporal endpoint is reachable, got %+v", res)
	}
	if res.Workflow != "DeploymentWorkflow" || res.WorkflowID == "" {
		t.Fatalf("unexpected dispatch result: %+v", res)
	}
}
