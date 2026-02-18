package usecase

import (
	"context"

	"make-gui/internal/domain"
)

type Introspector interface {
	ListTargets(ctx context.Context, opts domain.ListOptions) ([]domain.Target, error)
}

type Runner interface {
	RunTarget(ctx context.Context, opts domain.RunOptions) (domain.RunResult, error)
}

type ListTargetsUseCase struct {
	introspector Introspector
}

func NewListTargetsUseCase(introspector Introspector) ListTargetsUseCase {
	return ListTargetsUseCase{introspector: introspector}
}

func (u ListTargetsUseCase) Execute(ctx context.Context, opts domain.ListOptions) ([]domain.Target, error) {
	return u.introspector.ListTargets(ctx, opts)
}

type RunTargetUseCase struct {
	runner Runner
}

func NewRunTargetUseCase(runner Runner) RunTargetUseCase {
	return RunTargetUseCase{runner: runner}
}

func (u RunTargetUseCase) Execute(ctx context.Context, opts domain.RunOptions) (domain.RunResult, error) {
	return u.runner.RunTarget(ctx, opts)
}
