package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"make-gui/internal/domain"
)

type listUseCase interface {
	Execute(ctx context.Context, opts domain.ListOptions) ([]domain.Target, error)
}

type runUseCase interface {
	Execute(ctx context.Context, opts domain.RunOptions) (domain.RunResult, error)
}

type targetSelector interface {
	SelectTarget(targets []domain.Target, workingDir string) (UISelection, error)
	ToggleFavorite(workingDir, target string) error
	ShowTargetDetails(target domain.Target, runCommand string)
	ShowRunning(target string)
	AppendLog(stream domain.OutputStream, line string)
	ShowCompleted(status string, exitCode int)
}

type UIAction string

const (
	UIActionRun            UIAction = "run"
	UIActionDetails        UIAction = "details"
	UIActionToggleFavorite UIAction = "toggle-favorite"
	UIActionRefresh        UIAction = "refresh"
	UIActionQuit           UIAction = "quit"
)

type UISelection struct {
	Action UIAction
	Target domain.Target
}

type App struct {
	listUC listUseCase
	runUC  runUseCase
	ui     targetSelector
}

func NewApp(listUC listUseCase, runUC runUseCase, ui targetSelector) App {
	return App{listUC: listUC, runUC: runUC, ui: ui}
}

func (a App) Run(ctx context.Context, args []string) (stdout []string, stderr string, exitCode int) {
	fs := flag.NewFlagSet("make-gui", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var list bool
	var dir string
	var makefile string
	var makeBin string
	var dryRun bool

	fs.BoolVar(&list, "list", false, "list targets")
	fs.StringVar(&dir, "dir", "", "working directory")
	fs.StringVar(&makefile, "f", "", "path to Makefile")
	fs.StringVar(&makeBin, "make", "", "path to make binary")
	fs.BoolVar(&dryRun, "dry-run", false, "print command instead of running")

	if err := fs.Parse(args); err != nil {
		return nil, err.Error(), 2
	}

	listOpts := domain.ListOptions{Dir: strings.TrimSpace(dir), Makefile: strings.TrimSpace(makefile), MakeBin: strings.TrimSpace(makeBin)}
	targets, err := a.listUC.Execute(ctx, listOpts)
	if err != nil {
		return nil, fmt.Sprintf("list targets: %v", err), 1
	}

	if list {
		lines := make([]string, 0, len(targets))
		for _, target := range targets {
			lines = append(lines, target.Name)
		}
		return lines, "", 0
	}

	for {
		selection, err := a.ui.SelectTarget(targets, listOpts.Dir)
		if err != nil {
			return nil, fmt.Sprintf("select target: %v", err), 1
		}

		switch selection.Action {
		case UIActionQuit:
			return nil, "", 0
		case UIActionRefresh:
			targets, err = a.listUC.Execute(ctx, listOpts)
			if err != nil {
				return nil, fmt.Sprintf("list targets: %v", err), 1
			}
			continue
		case UIActionDetails:
			runCommand := buildRunCommand(listOpts, selection.Target.Name)
			a.ui.ShowTargetDetails(selection.Target, runCommand)
			continue
		case UIActionToggleFavorite:
			if err := a.ui.ToggleFavorite(listOpts.Dir, selection.Target.Name); err != nil {
				return nil, fmt.Sprintf("toggle favorite: %v", err), 1
			}
			continue
		case UIActionRun:
			selected := selection.Target.Name
			a.ui.ShowRunning(selected)

			runOpts := domain.RunOptions{
				Dir:      listOpts.Dir,
				Makefile: listOpts.Makefile,
				MakeBin:  listOpts.MakeBin,
				Target:   selected,
				DryRun:   dryRun,
				OnOutput: a.ui.AppendLog,
			}

			result, err := a.runUC.Execute(ctx, runOpts)
			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					a.ui.ShowCompleted("canceled", 130)
					return nil, "", 130
				}
				return nil, fmt.Sprintf("run target: %v", err), 1
			}

			status := "success"
			if result.ExitCode != 0 {
				status = "failed"
			}
			a.ui.ShowCompleted(status, result.ExitCode)

			if result.ExitCode != 0 {
				return nil, "", result.ExitCode
			}

			return nil, "", 0
		default:
			return nil, fmt.Sprintf("unknown UI action: %s", selection.Action), 1
		}
	}
}

func buildRunCommand(opts domain.ListOptions, target string) string {
	makeBin := strings.TrimSpace(opts.MakeBin)
	if makeBin == "" {
		makeBin = "make"
	}

	parts := []string{shellQuote(makeBin)}
	if strings.TrimSpace(opts.Makefile) != "" {
		parts = append(parts, "-f", shellQuote(opts.Makefile))
	}
	parts = append(parts, shellQuote(target))

	command := strings.Join(parts, " ")
	if strings.TrimSpace(opts.Dir) == "" {
		return command
	}

	return fmt.Sprintf("(cd %s && %s)", shellQuote(filepath.Clean(opts.Dir)), command)
}

// shellQuote wraps s in single quotes if it contains shell-special characters.
func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if strings.ContainsAny(s, " \t\n'\"\\$`!#&|;(){}*?[]") {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}
	return s
}
