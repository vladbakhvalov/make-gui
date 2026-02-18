package makeintrospect

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"make-gui/internal/domain"
)

func TestIntrospector_ListTargets(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell script test")
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "fake-make.sh")
	script := "#!/bin/sh\nprintf 'build:\ntest:\n%.o: %.c\n'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	introspector := NewIntrospector()
	targets, err := introspector.ListTargets(context.Background(), domain.ListOptions{MakeBin: bin})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(targets) != 2 || targets[0].Name != "build" || targets[1].Name != "test" {
		t.Fatalf("unexpected targets: %+v", targets)
	}
}

func TestIntrospector_ListTargets_ReturnsError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell script test")
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "fake-make-fail.sh")
	script := "#!/bin/sh\necho 'failed'\nexit 2\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	introspector := NewIntrospector()
	_, err := introspector.ListTargets(context.Background(), domain.ListOptions{MakeBin: bin})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestIntrospector_ListTargets_ParsesOutputOnNonZeroExit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell script test")
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "fake-make-exitone.sh")
	// Simulates make -prRn which outputs valid database but exits 1.
	script := "#!/bin/sh\nprintf 'build:\ntest:\n'\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	introspector := NewIntrospector()
	targets, err := introspector.ListTargets(context.Background(), domain.ListOptions{MakeBin: bin})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(targets) != 2 || targets[0].Name != "build" || targets[1].Name != "test" {
		t.Fatalf("unexpected targets: %+v", targets)
	}
}

func TestIntrospector_ListTargets_EnrichesDescriptions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell script test")
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "fake-make-desc.sh")
	script := "#!/bin/sh\nprintf 'build:\ntest:\nclean:\n'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	// Write a Makefile with ## descriptions in the same dir.
	mf := filepath.Join(tmp, "Makefile")
	mfContent := "build: ## Build the project\ntest: ## Run tests\nclean:\n"
	if err := os.WriteFile(mf, []byte(mfContent), 0o644); err != nil {
		t.Fatalf("write Makefile: %v", err)
	}

	introspector := NewIntrospector()
	targets, err := introspector.ListTargets(context.Background(), domain.ListOptions{MakeBin: bin, Dir: tmp})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(targets) != 3 {
		t.Fatalf("unexpected target count: %d", len(targets))
	}

	descByName := map[string]string{}
	for _, tgt := range targets {
		descByName[tgt.Name] = tgt.Description
	}

	if descByName["build"] != "Build the project" {
		t.Fatalf("expected build description, got: %q", descByName["build"])
	}
	if descByName["test"] != "Run tests" {
		t.Fatalf("expected test description, got: %q", descByName["test"])
	}
	if descByName["clean"] != "" {
		t.Fatalf("expected empty description for clean, got: %q", descByName["clean"])
	}
}
