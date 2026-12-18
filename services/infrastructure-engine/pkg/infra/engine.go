package infra

import (
	"context"

	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
	"github.com/infraview/cloud-platform/services/infrastructure-engine/internal/compiler"
	"github.com/infraview/cloud-platform/services/infrastructure-engine/internal/policy"
	"github.com/infraview/cloud-platform/services/infrastructure-engine/internal/runner"
)

type PolicyReport = policy.Report
type TrivyReport = policy.TrivyReport
type TrivyFinding = policy.TrivyFinding
type RunResult = runner.RunResult

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) CompileHCL(spec *cloudschema.InfraSpec) (string, error) {
	return compiler.CompileHCL(spec)
}

func (e *Engine) EvaluateOPA(ctx context.Context, spec *cloudschema.InfraSpec) (*PolicyReport, error) {
	return policy.EvaluateOPA(ctx, compiler.SynthesizePlanInput(spec))
}

func (e *Engine) ScanTrivy(ctx context.Context, hcl string) (*TrivyReport, error) {
	return policy.ScanTrivy(ctx, hcl)
}

func (e *Engine) RunPlan(ctx context.Context, stackID, hcl string, env []string) (*RunResult, error) {
	return runner.RunPlan(ctx, stackID, hcl, env)
}

func (e *Engine) RunApply(ctx context.Context, stackID string, env []string) (*RunResult, error) {
	return runner.RunApply(ctx, stackID, env)
}
