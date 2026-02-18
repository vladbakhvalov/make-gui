package makeintrospect

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseDescriptions_BasicPattern(t *testing.T) {
	content := `
.PHONY: build test lint

build: cmd/main.go ## Build the binary
test:  ## Run unit tests
lint:  ## Run linter
clean:
deploy: build test ## Deploy to production
`

	got := ParseDescriptions(content)
	want := map[string]string{
		"build":  "Build the binary",
		"test":   "Run unit tests",
		"lint":   "Run linter",
		"deploy": "Deploy to production",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected descriptions:\n  got:  %v\n  want: %v", got, want)
	}
}

func TestParseDescriptions_IgnoresNonDescriptionLines(t *testing.T) {
	content := `
# This is a regular comment
build:
	echo "building"
test: build
	echo "testing"
VAR=value ## This is not a target
`

	got := ParseDescriptions(content)
	if len(got) != 0 {
		t.Fatalf("expected no descriptions, got: %v", got)
	}
}

func TestParseDescriptions_FirstOccurrenceWins(t *testing.T) {
	content := `
build: ## First description
build: ## Second description
`

	got := ParseDescriptions(content)
	if got["build"] != "First description" {
		t.Fatalf("expected first description, got: %q", got["build"])
	}
}

func TestParseDescriptions_TrimsSpaces(t *testing.T) {
	content := `build:   ##   Lots of spaces   ` + "\n"

	got := ParseDescriptions(content)
	if got["build"] != "Lots of spaces" {
		t.Fatalf("unexpected description: %q", got["build"])
	}
}

func TestParseDescriptions_EmptyAfterHash(t *testing.T) {
	content := `build: ## ` + "\n"

	got := ParseDescriptions(content)
	if len(got) != 0 {
		t.Fatalf("expected no description for empty ##, got: %v", got)
	}
}

func TestParseDescriptions_WithDependencies(t *testing.T) {
	content := `
all: build test ## Build and test everything
build: cmd/main.go internal/ ## Compile binary
`

	got := ParseDescriptions(content)
	want := map[string]string{
		"all":   "Build and test everything",
		"build": "Compile binary",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected descriptions:\n  got:  %v\n  want: %v", got, want)
	}
}

func TestParseDescriptions_CyrillicDescriptions(t *testing.T) {
	content := `
build: ## Собрать проект
test:  ## Запустить тесты
`

	got := ParseDescriptions(content)
	want := map[string]string{
		"build": "Собрать проект",
		"test":  "Запустить тесты",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected descriptions:\n  got:  %v\n  want: %v", got, want)
	}
}

func TestParseDescriptions_TargetWithDots(t *testing.T) {
	content := `docker.build: ## Build Docker image` + "\n"

	got := ParseDescriptions(content)
	if got["docker.build"] != "Build Docker image" {
		t.Fatalf("unexpected description: %q", got["docker.build"])
	}
}

func TestFindMakefile_ExplicitPath(t *testing.T) {
	tmp := t.TempDir()
	f := filepath.Join(tmp, "custom.mk")
	os.WriteFile(f, []byte("all:"), 0o644)

	got := FindMakefile(tmp, "custom.mk")
	if got != f {
		t.Fatalf("unexpected path: %q, want %q", got, f)
	}
}

func TestFindMakefile_ExplicitAbsolute(t *testing.T) {
	tmp := t.TempDir()
	f := filepath.Join(tmp, "custom.mk")
	os.WriteFile(f, []byte("all:"), 0o644)

	got := FindMakefile("/other", f)
	if got != f {
		t.Fatalf("expected absolute path returned as-is, got: %q", got)
	}
}

func TestFindMakefile_DefaultMakefile(t *testing.T) {
	tmp := t.TempDir()
	f := filepath.Join(tmp, "Makefile")
	os.WriteFile(f, []byte("all:"), 0o644)

	got := FindMakefile(tmp, "")
	if got != f {
		t.Fatalf("unexpected path: %q, want %q", got, f)
	}
}

func TestFindMakefile_DefaultGNUmakefile(t *testing.T) {
	tmp := t.TempDir()
	// GNUmakefile has higher priority than Makefile
	os.WriteFile(filepath.Join(tmp, "Makefile"), []byte("all:"), 0o644)
	os.WriteFile(filepath.Join(tmp, "GNUmakefile"), []byte("all:"), 0o644)

	got := FindMakefile(tmp, "")
	want := filepath.Join(tmp, "GNUmakefile")
	if got != want {
		t.Fatalf("expected GNUmakefile (higher priority), got: %q", got)
	}
}

func TestFindMakefile_NotFound(t *testing.T) {
	tmp := t.TempDir()

	got := FindMakefile(tmp, "")
	if got != "" {
		t.Fatalf("expected empty string, got: %q", got)
	}
}

func TestFindMakefile_EmptyDir(t *testing.T) {
	// When dir is empty, should resolve relative to "."
	got := FindMakefile("", "Makefile")
	want := filepath.Join(".", "Makefile")
	if got != want {
		t.Fatalf("unexpected path: %q, want %q", got, want)
	}
}
