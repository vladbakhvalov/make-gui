package makeintrospect

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"make-gui/internal/domain"
)

type Introspector struct{}

func NewIntrospector() Introspector {
	return Introspector{}
}

func (i Introspector) ListTargets(ctx context.Context, opts domain.ListOptions) ([]domain.Target, error) {
	makeBin := opts.MakeBin
	if strings.TrimSpace(makeBin) == "" {
		makeBin = "make"
	}

	args := []string{"-prRn"}
	if opts.Makefile != "" {
		args = append(args, "-f", opts.Makefile)
	}

	cmd := exec.CommandContext(ctx, makeBin, args...)
	if opts.Dir != "" {
		cmd.Dir = opts.Dir
	}

	out, err := cmd.CombinedOutput()
	if err != nil {
		// make -prRn commonly exits non-zero (e.g. undefined variables,
		// missing includes) yet still produces a valid database dump.
		// Try to parse targets; only fail when the command truly could not
		// run or produced no useful targets.
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return nil, fmt.Errorf("introspect make targets: %w; output: %s", err, string(out))
		}

		names := ParseTargets(string(out), ParseOptions{PreferFilesSection: true})
		if len(names) == 0 {
			return nil, fmt.Errorf("introspect make targets: %w; output: %s", err, string(out))
		}

		return i.buildTargets(names, opts), nil
	}

	names := ParseTargets(string(out), ParseOptions{PreferFilesSection: true})
	return i.buildTargets(names, opts), nil
}

// buildTargets converts target names into domain.Target structs, enriching
// them with descriptions parsed from the Makefile source (## convention).
func (i Introspector) buildTargets(names []string, opts domain.ListOptions) []domain.Target {
	descriptions := i.loadDescriptions(opts.Dir, opts.Makefile)

	targets := make([]domain.Target, 0, len(names))
	for _, name := range names {
		t := domain.Target{Name: name, Source: "make"}
		if desc, ok := descriptions[name]; ok {
			t.Description = desc
		}
		targets = append(targets, t)
	}
	return targets
}

// loadDescriptions reads the Makefile and extracts ## descriptions.
// Returns an empty map on any error (best-effort).
func (i Introspector) loadDescriptions(dir, makefile string) map[string]string {
	path := FindMakefile(dir, makefile)
	if path == "" {
		return nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	return ParseDescriptions(string(content))
}
