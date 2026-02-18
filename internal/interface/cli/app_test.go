package cli

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"make-gui/internal/domain"
)

type listUCStub struct {
	responses [][]domain.Target
	err       error
	called    int
}

func (s *listUCStub) Execute(_ context.Context, _ domain.ListOptions) ([]domain.Target, error) {
	if s.err != nil {
		return nil, s.err
	}
	if len(s.responses) == 0 {
		return nil, nil
	}
	idx := s.called
	if idx >= len(s.responses) {
		idx = len(s.responses) - 1
	}
	s.called++
	return s.responses[idx], nil
}

type runUCStub struct {
	result domain.RunResult
	err    error
	called bool
	last   domain.RunOptions
}

func (s *runUCStub) Execute(_ context.Context, opts domain.RunOptions) (domain.RunResult, error) {
	s.called = true
	s.last = opts
	if s.err != nil {
		return domain.RunResult{}, s.err
	}
	if opts.OnOutput != nil {
		for _, line := range strings.Split(strings.TrimSpace(s.result.Output), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			opts.OnOutput(domain.OutputStreamStdout, line)
		}
	}
	return s.result, nil
}

type uiStub struct {
	selections    []UISelection
	err           error
	running       string
	logs          []string
	status        string
	exitCode      int
	toggled       []string
	shownDetails  []string
	selectionCall int
}

func (u *uiStub) SelectTarget(_ []domain.Target, _ string) (UISelection, error) {
	if u.err != nil {
		return UISelection{}, u.err
	}
	if u.selectionCall >= len(u.selections) {
		return UISelection{}, errors.New("no selection prepared")
	}
	selection := u.selections[u.selectionCall]
	u.selectionCall++
	return selection, nil
}

func (u *uiStub) ToggleFavorite(_ string, target string) error {
	u.toggled = append(u.toggled, target)
	return nil
}

func (u *uiStub) ShowTargetDetails(target domain.Target, runCommand string) {
	u.shownDetails = append(u.shownDetails, target.Name+"|"+runCommand)
}

func (u *uiStub) ShowRunning(target string) {
	u.running = target
}

func (u *uiStub) AppendLog(_ domain.OutputStream, line string) {
	u.logs = append(u.logs, line)
}

func (u *uiStub) ShowCompleted(status string, exitCode int) {
	u.status = status
	u.exitCode = exitCode
}

func TestApp_Run_ListMode(t *testing.T) {
	app := NewApp(
		&listUCStub{responses: [][]domain.Target{{{Name: "build"}, {Name: "test"}}}},
		&runUCStub{},
		&uiStub{},
	)

	out, errOut, code := app.Run(context.Background(), []string{"--list"})

	if code != 0 {
		t.Fatalf("unexpected exit code: %d", code)
	}
	if errOut != "" {
		t.Fatalf("unexpected stderr: %s", errOut)
	}
	want := []string{"build", "test"}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("unexpected stdout: got=%v want=%v", out, want)
	}
}

func TestApp_Run_InteractiveModeRunsSelectedTarget(t *testing.T) {
	run := &runUCStub{result: domain.RunResult{ExitCode: 0, Output: "done"}}
	ui := &uiStub{selections: []UISelection{{Action: UIActionRun, Target: domain.Target{Name: "test"}}}}
	app := NewApp(
		&listUCStub{responses: [][]domain.Target{{{Name: "build"}, {Name: "test"}}}},
		run,
		ui,
	)

	out, errOut, code := app.Run(context.Background(), nil)

	if code != 0 {
		t.Fatalf("unexpected exit code: %d", code)
	}
	if errOut != "" {
		t.Fatalf("unexpected stderr: %s", errOut)
	}
	if !run.called {
		t.Fatal("expected run usecase to be called")
	}
	if run.last.Target != "test" {
		t.Fatalf("unexpected target: %s", run.last.Target)
	}
	if len(out) != 0 {
		t.Fatalf("expected no buffered stdout in interactive mode, got: %v", out)
	}
	if ui.running != "test" {
		t.Fatalf("unexpected running target: %s", ui.running)
	}
	if !reflect.DeepEqual(ui.logs, []string{"done"}) {
		t.Fatalf("unexpected logs: %v", ui.logs)
	}
	if ui.status != "success" || ui.exitCode != 0 {
		t.Fatalf("unexpected completion: status=%s exit=%d", ui.status, ui.exitCode)
	}
}

func TestApp_Run_ReturnsErrorFromList(t *testing.T) {
	app := NewApp(
		&listUCStub{err: errors.New("list failed")},
		&runUCStub{},
		&uiStub{},
	)

	_, errOut, code := app.Run(context.Background(), []string{"--list"})

	if code == 0 {
		t.Fatal("expected non-zero exit code")
	}
	if errOut == "" {
		t.Fatal("expected stderr")
	}
}

func TestApp_Run_CanceledExecution(t *testing.T) {
	run := &runUCStub{err: context.Canceled}
	ui := &uiStub{selections: []UISelection{{Action: UIActionRun, Target: domain.Target{Name: "test"}}}}
	app := NewApp(
		&listUCStub{responses: [][]domain.Target{{{Name: "test"}}}},
		run,
		ui,
	)

	out, errOut, code := app.Run(context.Background(), nil)

	if code != 130 {
		t.Fatalf("unexpected exit code: %d", code)
	}
	if errOut != "" {
		t.Fatalf("unexpected stderr: %s", errOut)
	}
	if len(out) != 0 {
		t.Fatalf("expected no buffered stdout in interactive mode, got: %v", out)
	}
	if ui.running != "test" {
		t.Fatalf("unexpected running target: %s", ui.running)
	}
	if ui.status != "canceled" || ui.exitCode != 130 {
		t.Fatalf("unexpected completion: status=%s exit=%d", ui.status, ui.exitCode)
	}
}

func TestApp_Run_FailedExecutionStatus(t *testing.T) {
	run := &runUCStub{result: domain.RunResult{ExitCode: 2, Output: "boom"}}
	ui := &uiStub{selections: []UISelection{{Action: UIActionRun, Target: domain.Target{Name: "test"}}}}
	app := NewApp(
		&listUCStub{responses: [][]domain.Target{{{Name: "test"}}}},
		run,
		ui,
	)

	out, errOut, code := app.Run(context.Background(), nil)

	if code != 2 {
		t.Fatalf("unexpected exit code: %d", code)
	}
	if errOut != "" {
		t.Fatalf("unexpected stderr: %s", errOut)
	}
	if len(out) != 0 {
		t.Fatalf("expected no buffered stdout in interactive mode, got: %v", out)
	}
	if ui.running != "test" {
		t.Fatalf("unexpected running target: %s", ui.running)
	}
	if !reflect.DeepEqual(ui.logs, []string{"boom"}) {
		t.Fatalf("unexpected logs: %v", ui.logs)
	}
	if ui.status != "failed" || ui.exitCode != 2 {
		t.Fatalf("unexpected completion: status=%s exit=%d", ui.status, ui.exitCode)
	}
}

func TestApp_Run_RefreshThenRun(t *testing.T) {
	run := &runUCStub{result: domain.RunResult{ExitCode: 0, Output: "ok"}}
	ui := &uiStub{selections: []UISelection{
		{Action: UIActionRefresh, Target: domain.Target{Name: "build"}},
		{Action: UIActionRun, Target: domain.Target{Name: "test"}},
	}}
	list := &listUCStub{responses: [][]domain.Target{
		{{Name: "build"}},
		{{Name: "test"}},
	}}

	app := NewApp(list, run, ui)

	_, errOut, code := app.Run(context.Background(), nil)

	if code != 0 {
		t.Fatalf("unexpected exit code: %d", code)
	}
	if errOut != "" {
		t.Fatalf("unexpected stderr: %s", errOut)
	}
	if run.last.Target != "test" {
		t.Fatalf("unexpected run target: %s", run.last.Target)
	}
}

func TestApp_Run_DetailsAndFavoriteThenQuit(t *testing.T) {
	ui := &uiStub{selections: []UISelection{
		{Action: UIActionDetails, Target: domain.Target{Name: "build", Description: "Build app", Source: "make"}},
		{Action: UIActionToggleFavorite, Target: domain.Target{Name: "build"}},
		{Action: UIActionQuit, Target: domain.Target{Name: "build"}},
	}}
	app := NewApp(
		&listUCStub{responses: [][]domain.Target{{{Name: "build", Description: "Build app", Source: "make"}}}},
		&runUCStub{},
		ui,
	)

	_, errOut, code := app.Run(context.Background(), []string{"--dir", "/tmp/project", "--make", "gmake", "-f", "Makefile.custom"})

	if code != 0 {
		t.Fatalf("unexpected exit code: %d", code)
	}
	if errOut != "" {
		t.Fatalf("unexpected stderr: %s", errOut)
	}
	if !reflect.DeepEqual(ui.toggled, []string{"build"}) {
		t.Fatalf("unexpected toggled favorites: %v", ui.toggled)
	}
	if len(ui.shownDetails) != 1 {
		t.Fatalf("expected details to be shown once, got=%v", ui.shownDetails)
	}
	if !strings.Contains(ui.shownDetails[0], "gmake -f Makefile.custom build") {
		t.Fatalf("unexpected details command: %v", ui.shownDetails)
	}
}

func TestBuildRunCommand_QuotesPathsWithSpaces(t *testing.T) {
	opts := domain.ListOptions{Dir: "/my project/dir", Makefile: "My Makefile"}
	cmd := buildRunCommand(opts, "build")
	if !strings.Contains(cmd, "'/my project/dir'") {
		t.Fatalf("expected quoted dir in command, got: %s", cmd)
	}
	if !strings.Contains(cmd, "-f 'My Makefile'") {
		t.Fatalf("expected quoted makefile in command, got: %s", cmd)
	}
}

func TestBuildRunCommand_NoQuotesForSimplePaths(t *testing.T) {
	opts := domain.ListOptions{Dir: "/tmp/project", MakeBin: "gmake", Makefile: "Makefile"}
	cmd := buildRunCommand(opts, "build")
	want := "(cd /tmp/project && gmake -f Makefile build)"
	if cmd != want {
		t.Fatalf("unexpected command: got=%q want=%q", cmd, want)
	}
}
