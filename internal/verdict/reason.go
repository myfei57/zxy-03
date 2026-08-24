// Package verdict implements final review, appeal and the review state
// machine.
package verdict

import (
	"errors"
	"strings"
)

// NormalizeReason maps an empty reason to the explicit unspecified value.
func NormalizeReason(reason string) string {
	if strings.TrimSpace(reason) == "" {
		return "unspecified"
	}
	return strings.TrimSpace(reason)
}

// ValidateReason rejects empty or placeholder reasons at finalization.
func ValidateReason(reason string) error {
	if NormalizeReason(reason) == "unspecified" {
		return errors.New("a rejection reason is required")
	}
	return nil
}
