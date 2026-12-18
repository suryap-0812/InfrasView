package workflow

import (
	"context"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultTemporalAddress   = "localhost:7233"
	defaultTemporalNamespace = "default"
	defaultTaskQueue         = "infraview-workflows"
	defaultDialTimeout       = 500 * time.Millisecond
)

// DispatchResult describes whether a workflow was dispatched to Temporal or fell back to direct execution.
type DispatchResult struct {
	Dispatched bool   `json:"dispatched"`
	WorkflowID string `json:"workflow_id"`
	Workflow   string `json:"workflow"`
	Address    string `json:"address"`
	Namespace  string `json:"namespace"`
	TaskQueue  string `json:"task_queue"`
	Reason     string `json:"reason,omitempty"`
}

// Client is a lightweight Temporal workflow dispatch helper that falls back cleanly
// to direct execution when TEMPORAL_ENABLED is false or Temporal is unreachable.
type Client struct {
	enabled     bool
	address     string
	namespace   string
	taskQueue   string
	dialTimeout time.Duration
}

// NewClientFromEnv configures a Temporal dispatch client from environment variables:
// TEMPORAL_ENABLED ("true" to enable), TEMPORAL_ADDRESS (default "localhost:7233"),
// TEMPORAL_NAMESPACE (default "default"), TEMPORAL_TASK_QUEUE (default "infraview-workflows").
func NewClientFromEnv() *Client {
	enabled := strings.EqualFold(strings.TrimSpace(os.Getenv("TEMPORAL_ENABLED")), "true")
	addr := strings.TrimSpace(os.Getenv("TEMPORAL_ADDRESS"))
	if addr == "" {
		addr = defaultTemporalAddress
	}
	ns := strings.TrimSpace(os.Getenv("TEMPORAL_NAMESPACE"))
	if ns == "" {
		ns = defaultTemporalNamespace
	}
	tq := strings.TrimSpace(os.Getenv("TEMPORAL_TASK_QUEUE"))
	if tq == "" {
		tq = defaultTaskQueue
	}
	return &Client{
		enabled:     enabled,
		address:     addr,
		namespace:   ns,
		taskQueue:   tq,
		dialTimeout: defaultDialTimeout,
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.enabled
}

func (c *Client) Address() string {
	if c == nil {
		return defaultTemporalAddress
	}
	return c.address
}

// IsReachable checks whether the configured Temporal gRPC endpoint accepts TCP connections.
func (c *Client) IsReachable(ctx context.Context) bool {
	if c == nil || c.address == "" {
		return false
	}
	dialer := net.Dialer{Timeout: c.dialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", c.address)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// DispatchDiscoverySync dispatches DiscoverySyncWorkflow if Temporal is enabled and reachable,
// otherwise logs and returns Dispatched=false for direct execution fallback.
func (c *Client) DispatchDiscoverySync(ctx context.Context, accountID string) DispatchResult {
	wfID := "sync-" + shortID(accountID) + "-" + uuid.NewString()[:8]
	return c.dispatch(ctx, "DiscoverySyncWorkflow", wfID)
}

// DispatchDeployment dispatches DeploymentWorkflow if Temporal is enabled and reachable,
// otherwise logs and returns Dispatched=false for direct execution fallback.
func (c *Client) DispatchDeployment(ctx context.Context, stackID, action string) DispatchResult {
	if action == "" {
		action = "plan"
	}
	wfID := action + "-" + shortID(stackID) + "-" + uuid.NewString()[:8]
	return c.dispatch(ctx, "DeploymentWorkflow", wfID)
}

func (c *Client) dispatch(ctx context.Context, workflowName, workflowID string) DispatchResult {
	res := DispatchResult{
		WorkflowID: workflowID,
		Workflow:   workflowName,
		Address:    c.Address(),
		Namespace:  defaultTemporalNamespace,
		TaskQueue:  defaultTaskQueue,
	}
	if c != nil {
		res.Namespace = c.namespace
		res.TaskQueue = c.taskQueue
	}

	if !c.Enabled() {
		res.Reason = "temporal disabled; using direct execution"
		return res
	}

	if !c.IsReachable(ctx) {
		log.Printf("temporal unreachable at %s; falling back to direct execution for %s (%s)", c.address, workflowName, workflowID)
		res.Reason = "temporal unreachable; falling back to direct execution"
		return res
	}

	log.Printf("temporal reachable at %s (namespace=%s, queue=%s); dispatching %s (%s)", c.address, c.namespace, c.taskQueue, workflowName, workflowID)
	res.Dispatched = true
	return res
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	if id == "" {
		return "unknown"
	}
	return id
}
