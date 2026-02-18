package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"make-gui/internal/domain"
)

type fakeIntrospector struct {
	targets []domain.Target
	err     error
}

func (f fakeIntrospector) ListTargets(_ context.Context, _ domain.ListOptions) ([]domain.Target, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.targets, nil
}

type fakeRunner struct {
	result domain.RunResult
	err    error
}

func (f fakeRunner) RunTarget(_ context.Context, _ domain.RunOptions) (domain.RunResult, error) {
	if f.err != nil {
		return domain.RunResult{}, f.err
	}
	return f.result, nil
}

func TestListTargets_UsesIntrospector(t *testing.T) {
	want := []domain.Target{{Name: "build"}, {Name: "test"}}
	uc := NewListTargetsUseCase(fakeIntrospector{targets: want})

	got, err := uc.Execute(context.Background(), domain.ListOptions{Dir: "."})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected targets: got=%v want=%v", got, want)
	}
}

func TestListTargets_PropagatesError(t *testing.T) {
	uc := NewListTargetsUseCase(fakeIntrospector{err: errors.New("boom")})

	_, err := uc.Execute(context.Background(), domain.ListOptions{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunTarget_UsesRunner(t *testing.T) {
	want := domain.RunResult{ExitCode: 0, Output: "ok"}
	uc := NewRunTargetUseCase(fakeRunner{result: want})

	got, err := uc.Execute(context.Background(), domain.RunOptions{Target: "build"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected result: got=%v want=%v", got, want)
	}
}

func TestRunTarget_PropagatesError(t *testing.T) {
	uc := NewRunTargetUseCase(fakeRunner{err: errors.New("boom")})

	_, err := uc.Execute(context.Background(), domain.RunOptions{Target: "build"})
	if err == nil {
		t.Fatal("expected error")
	}
}
