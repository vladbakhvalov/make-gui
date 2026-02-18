package makeintrospect

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// descriptionPattern matches lines like:
//
//	build: ## Build the project
//	test:  deps ## Run tests
//
// It captures the target name and the text after "##".
var descriptionPattern = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9._-]*)\s*:.*?##\s*(.+)$`)

// ParseDescriptions extracts target → description mappings from raw Makefile
// content. It looks for the common "## comment" convention.
func ParseDescriptions(content string) map[string]string {
	descriptions := make(map[string]string)

	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimRight(line, "\r")
		match := descriptionPattern.FindStringSubmatch(line)
		if len(match) != 3 {
			continue
		}

		target := match[1]
		desc := strings.TrimSpace(match[2])
		if desc == "" {
			continue
		}

		// First occurrence wins (in case of duplicate targets).
		if _, exists := descriptions[target]; !exists {
			descriptions[target] = desc
		}
	}

	return descriptions
}

// defaultMakefileNames lists filenames that GNU Make searches, in priority order.
var defaultMakefileNames = []string{"GNUmakefile", "Makefile", "makefile"}

// FindMakefile returns the path to the Makefile to read for descriptions.
// If explicit is non-empty, it is used directly (resolved relative to dir).
// Otherwise, the standard names are probed in dir (or ".").
func FindMakefile(dir, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		if filepath.IsAbs(explicit) {
			return explicit
		}
		base := dir
		if base == "" {
			base = "."
		}
		return filepath.Join(base, explicit)
	}

	base := dir
	if base == "" {
		base = "."
	}

	for _, name := range defaultMakefileNames {
		path := filepath.Join(base, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}

	return ""
}
