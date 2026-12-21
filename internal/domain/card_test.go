package domain_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"apontador/internal/domain"
)

// RN-01: card keys are normalized (trim + upper case) and validated against
// ^[A-Z][A-Z0-9_]{1,9}-[1-9][0-9]{0,8}$.

func TestParseCardKey_ValidKeys(t *testing.T) {
	tests := []string{
		"PROJ-1",
		"AB-123",
		"A1_B-42",
		"ABCDEFGHIJ-999999999",
		"AB_-7",      // underscore allowed after the first letter
		"A9-1000000", // digits allowed in the project part
	}

	for _, raw := range tests {
		t.Run(raw, func(t *testing.T) {
			got, err := domain.ParseCardKey(raw)
			if err != nil {
				t.Fatalf("ParseCardKey(%q) returned error %v, want nil", raw, err)
			}
			if got != domain.CardKey(raw) {
				t.Fatalf("ParseCardKey(%q) = %q, want %q", raw, got, raw)
			}
			if got.String() != raw {
				t.Fatalf("ParseCardKey(%q).String() = %q, want %q", raw, got.String(), raw)
			}
		})
	}
}

func TestParseCardKey_NormalizesCaseAndSpaces(t *testing.T) {
	tests := []struct {
		raw  string
		want domain.CardKey
	}{
		{raw: "  proj-123 \t", want: "PROJ-123"},
		{raw: "Proj-123", want: "PROJ-123"},
		{raw: "\nab_c-9\r\n", want: "AB_C-9"},
		{raw: "a1_b-42", want: "A1_B-42"},
	}

	for _, tt := range tests {
		t.Run(strconv.Quote(tt.raw), func(t *testing.T) {
			got, err := domain.ParseCardKey(tt.raw)
			if err != nil {
				t.Fatalf("ParseCardKey(%q) returned error %v, want nil", tt.raw, err)
			}
			if got != tt.want {
				t.Fatalf("ParseCardKey(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseCardKey_InvalidKeys(t *testing.T) {
	tests := []struct {
		raw    string
		reason string
	}{
		{raw: "", reason: "empty"},
		{raw: "   ", reason: "only spaces"},
		{raw: "PROJ", reason: "no hyphen nor number"},
		{raw: "PROJ-", reason: "no number"},
		{raw: "-123", reason: "no project"},
		{raw: "123-45", reason: "project starts with a digit"},
		{raw: "P-1", reason: "project shorter than 2 characters"},
		{raw: "PROJ-0", reason: "number is zero"},
		{raw: "PROJ-01", reason: "number has a leading zero"},
		{raw: "PROJ 123", reason: "space instead of hyphen"},
		{raw: "PROJ-12a", reason: "letter in the number"},
		{raw: "ABCDEFGHIJK-1", reason: "project longer than 10 characters"},
		{raw: "PRÓJ-1", reason: "non-ASCII letter"},
		{raw: "PROJ-1234567890", reason: "number longer than 9 digits"},
		{raw: "_PROJ-1", reason: "project starts with an underscore"},
		{raw: "PR-OJ-1", reason: "more than one hyphen"},
		{raw: "PROJ--1", reason: "double hyphen"},
		{raw: "PROJ-1 2", reason: "inner space"},
		{raw: "PROJ_1", reason: "underscore instead of hyphen"},
	}

	for _, tt := range tests {
		t.Run(strconv.Quote(tt.raw), func(t *testing.T) {
			got, err := domain.ParseCardKey(tt.raw)
			if !errors.Is(err, domain.ErrInvalidCardKey) {
				t.Fatalf("ParseCardKey(%q) (%s) error = %v, want errors.Is(err, ErrInvalidCardKey)", tt.raw, tt.reason, err)
			}
			if got != "" {
				t.Fatalf("ParseCardKey(%q) (%s) = %q, want empty key on error", tt.raw, tt.reason, got)
			}
			// The original input is quoted in the message to help debugging.
			if !strings.Contains(err.Error(), strconv.Quote(tt.raw)) {
				t.Fatalf("ParseCardKey(%q) error message %q does not contain the quoted input", tt.raw, err.Error())
			}
		})
	}
}

func TestCardKey_Project(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{raw: "PROJ-123", want: "PROJ"},
		{raw: "A1_B-42", want: "A1_B"},
		{raw: "ABCDEFGHIJ-999999999", want: "ABCDEFGHIJ"},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			key, err := domain.ParseCardKey(tt.raw)
			if err != nil {
				t.Fatalf("ParseCardKey(%q) returned error %v", tt.raw, err)
			}
			if got := key.Project(); got != tt.want {
				t.Fatalf("CardKey(%q).Project() = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
