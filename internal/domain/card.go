// Package domain holds the entities, invariants and pure calculations of the
// time tracker. It depends only on the standard library.
package domain

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// cardKeyPattern is the Jira issue key format accepted by the app (RN-01):
// a project of 2 to 10 characters starting with a letter, a hyphen and a
// number from 1 to 999999999 without leading zeros. Compiled once, never
// reassigned.
var cardKeyPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,9}-[1-9][0-9]{0,8}$`)

// CardKey is a normalized, validated Jira issue key such as "PROJ-123".
type CardKey string

// ParseCardKey trims and upper-cases raw, then validates it against the card
// key format. Invalid input yields an error wrapping ErrInvalidCardKey.
func ParseCardKey(raw string) (CardKey, error) {
	normalized := strings.ToUpper(strings.TrimSpace(raw))
	if !cardKeyPattern.MatchString(normalized) {
		return "", fmt.Errorf("%w: %q", ErrInvalidCardKey, raw)
	}
	return CardKey(normalized), nil
}

// String returns the key as text.
func (k CardKey) String() string {
	return string(k)
}

// Project returns the part of the key before the hyphen: "PROJ-123" → "PROJ".
func (k CardKey) Project() string {
	project, _, _ := strings.Cut(string(k), "-")
	return project
}

// Card is a Jira card the user tracks time against.
type Card struct {
	Key CardKey
	// Title is reserved for the Jira integration; it is empty in the MVP.
	Title     string
	CreatedAt time.Time
}
