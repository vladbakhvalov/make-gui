package makeintrospect

import (
	"regexp"
	"sort"
	"strings"
)

var ruleLinePattern = regexp.MustCompile(`^([^:#=\s][^:=\t ]*):+`) // target: deps

type ParseOptions struct {
	PreferFilesSection bool
}

func ParseTargetsFromMakeOutput(output string) []string {
	return ParseTargets(output, ParseOptions{PreferFilesSection: true})
}

func ParseTargets(output string, opts ParseOptions) []string {
	lines := inputLines(output, opts)
	unique := map[string]struct{}{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		match := ruleLinePattern.FindStringSubmatch(line)
		if len(match) != 2 {
			continue
		}

		target := match[1]
		if shouldSkipTarget(target) {
			continue
		}

		unique[target] = struct{}{}
	}

	targets := make([]string, 0, len(unique))
	for target := range unique {
		targets = append(targets, target)
	}
	sort.Strings(targets)
	return targets
}

func inputLines(output string, opts ParseOptions) []string {
	if !opts.PreferFilesSection {
		return strings.Split(output, "\n")
	}

	section, ok := filesSection(output)
	if !ok {
		return strings.Split(output, "\n")
	}

	return strings.Split(section, "\n")
}

func filesSection(output string) (string, bool) {
	lines := strings.Split(output, "\n")
	inFiles := false
	collected := make([]string, 0, len(lines))

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)

		if line == "# Files" {
			inFiles = true
			continue
		}

		if !inFiles {
			continue
		}

		if isFilesSectionEnd(line) {
			break
		}

		collected = append(collected, rawLine)
	}

	if !inFiles || len(collected) == 0 {
		return "", false
	}

	return strings.Join(collected, "\n"), true
}

func isFilesSectionEnd(line string) bool {
	return line == "# VPATH Search Paths" ||
		line == "# Implicit Rules" ||
		strings.HasPrefix(line, "# files hash-table stats:") ||
		strings.HasPrefix(line, "# Finished Make data base")
}

func shouldSkipTarget(target string) bool {
	if strings.Contains(target, "%") {
		return true
	}
	if strings.ContainsAny(target, " \t") {
		return true
	}
	if strings.Contains(target, "$") {
		return true
	}
	if strings.HasPrefix(target, ".") {
		return true
	}
	if strings.HasPrefix(target, "_") {
		return true
	}
	if len(target) < 2 {
		return true
	}
	return false
}
