package utils

import (
	"fmt"
	"regexp"
)

var projectNameRegex = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func ValidateProjectName(name string) error {
	if !projectNameRegex.MatchString(name) {
		return fmt.Errorf("invalid project name %q: use 1-63 lowercase letters, digits or internal hyphens", name)
	}
	return nil
}

var envIDRegex = regexp.MustCompile(`^[a-z][a-z0-9-]{1,61}[a-z0-9]$`)

// ValidateEnvID rejects identifiers that are unsafe for state keys, paths, and
// tool project names.
func ValidateEnvID(id string) error {
	if id == "" {
		return fmt.Errorf("environment ID is required")
	}

	if !envIDRegex.MatchString(id) {
		return fmt.Errorf(
			"invalid environment ID %q: must match %s (e.g. pr-123, dev-alice)",
			id,
			envIDRegex.String(),
		)
	}

	return nil
}
