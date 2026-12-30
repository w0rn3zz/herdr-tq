package model

import (
	"regexp"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/i18n"
)

// Task folders and branch names also need room for the number and suffixes.
const maxTaskPrefix = 64

var taskPrefix = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

func TaskPrefix(value string) (string, error) {
	if len(value) > maxTaskPrefix {
		return "", i18n.Errorf("task prefix must be at most %d characters", maxTaskPrefix)
	}
	if !taskPrefix.MatchString(value) {
		return "", i18n.Errorf("invalid task prefix %q: start with an ASCII letter and use only ASCII letters, digits and underscores", value)
	}
	return strings.ToUpper(value), nil
}
