package makeintrospect

import (
	"reflect"
	"testing"
)

func TestParseTargetsFromMakeOutput(t *testing.T) {
	input := `
# Not a target
.DEFAULT_GOAL := help
build: cmd/api/main.go
test: ## run tests
clean:
%.o: %.c
very weird target: dep
_internal: dep
a: dep
all: build test
install: all
`

	got := ParseTargetsFromMakeOutput(input)
	want := []string{"all", "build", "clean", "install", "test"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected targets: got=%v want=%v", got, want)
	}
}

func TestParseTargetsFromMakeOutput_DeduplicatesAndSorts(t *testing.T) {
	input := `
test:
build:
test:
`

	got := ParseTargetsFromMakeOutput(input)
	want := []string{"build", "test"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected targets: got=%v want=%v", got, want)
	}
}

func TestParseTargets_PrefersFilesSection(t *testing.T) {
	input := `
# Implicit Rules
builtin:
# Files
build: cmd/api/main.go
test: ## run tests
clean::
# files hash-table stats:
`

	got := ParseTargets(input, ParseOptions{PreferFilesSection: true})
	want := []string{"build", "clean", "test"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected targets: got=%v want=%v", got, want)
	}
}

func TestParseTargets_FallbackWhenFilesSectionMissing(t *testing.T) {
	input := `
build:
test:
`

	got := ParseTargets(input, ParseOptions{PreferFilesSection: true})
	want := []string{"build", "test"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected targets: got=%v want=%v", got, want)
	}
}

func TestParseTargets_SkipsSpecialTargets(t *testing.T) {
	input := `
# Files
.PHONY: build test
%pattern:
$(VAR):
_internal:
a:
build:
# Finished Make data base on Tue Feb 17 11:00:00 2026
`

	got := ParseTargets(input, ParseOptions{PreferFilesSection: true})
	want := []string{"build"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected targets: got=%v want=%v", got, want)
	}
}
