package main

import (
	"log"
	"os"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"github.com/infraview/cloud-platform/services/workflow-engine/internal/activities"
	"github.com/infraview/cloud-platform/services/workflow-engine/internal/workflows"
)

func main() {
	temporalAddr := envOrDefault("TEMPORAL_ADDRESS", "localhost:7233")
	namespace := envOrDefault("TEMPORAL_NAMESPACE", "default")
	controlPlaneURL := envOrDefault("CONTROL_PLANE_URL", "http://localhost:8080")

	c, err := client.Dial(client.Options{
		HostPort:  temporalAddr,
		Namespace: namespace,
	})
	if err != nil {
		log.Fatalf("unable to create Temporal client (%s): %v", temporalAddr, err)
	}
	defer c.Close()

	w := worker.New(c, workflows.TaskQueue, worker.Options{})

	w.RegisterWorkflow(workflows.DiscoverySyncWorkflow)
	w.RegisterWorkflow(workflows.DeploymentWorkflow)

	act := activities.NewActivities(controlPlaneURL)
	w.RegisterActivity(act)

	log.Printf("workflow-engine worker starting (temporal=%s, namespace=%s, queue=%s)", temporalAddr, namespace, workflows.TaskQueue)
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalf("worker exited with error: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
