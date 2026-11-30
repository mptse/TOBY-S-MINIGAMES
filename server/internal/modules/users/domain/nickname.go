package domain

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	MinNicknameLength = 3
	MaxNicknameLength = 24
)

var reservedGuestPrefixes = []string{"invitado_", "guest_"}

// NormalizePlayerName sanitiza el nombre ingresado para preservar un display_name seguro
// y deriva su version canonical (nickname) para garantizar unicidad.
func NormalizePlayerName(raw string) (string, string, error) {
	normalized := norm.NFKC.String(raw)

	var sanitized strings.Builder
	lastWasSpace := false
	for _, r := range normalized {
		if r == '#' {
			return "", "", errors.New("nickname cannot contain '#'")
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		if unicode.IsSpace(r) {
			if !lastWasSpace {
				sanitized.WriteRune(' ')
				lastWasSpace = true
			}
			continue
		}
		if !isAllowedDisplayRune(r) {
			return "", "", fmt.Errorf("nickname contains unsupported character: %q", r)
		}
		sanitized.WriteRune(r)
		lastWasSpace = false
	}

	displayName := strings.TrimSpace(sanitized.String())
	runeCount := utf8.RuneCountInString(displayName)
	if runeCount < MinNicknameLength || runeCount > MaxNicknameLength {
		return "", "", fmt.Errorf("nickname must be between %d and %d characters", MinNicknameLength, MaxNicknameLength)
	}

	canonicalName, err := canonicalizeDisplayName(displayName)
	if err != nil {
		return "", "", err
	}

	return displayName, canonicalName, nil
}

// ValidateRegisteredCanonical rechaza prefijos reservados exclusivamente para sesiones guest.
func ValidateRegisteredCanonical(canonical string) error {
	for _, prefix := range reservedGuestPrefixes {
		if strings.HasPrefix(canonical, prefix) {
			return fmt.Errorf("nickname prefix %q is reserved for guest sessions", prefix)
		}
	}
	return nil
}

func isAllowedDisplayRune(r rune) bool {
	if r >= '0' && r <= '9' {
		return true
	}
	if r == '_' || r == '-' {
		return true
	}
	return unicode.Is(unicode.Latin, r)
}

func canonicalizeDisplayName(displayName string) (string, error) {
	t := transform.Chain(norm.NFKD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	stripped, _, err := transform.String(t, displayName)
	if err != nil {
		return "", fmt.Errorf("failed to canonicalize nickname: %w", err)
	}

	var b strings.Builder
	hasAlnum := false
	for _, r := range strings.ToLower(stripped) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			hasAlnum = true
		case r == ' ' || r == '_' || r == '-':
			b.WriteRune('_')
		}
	}

	canonical := strings.Trim(b.String(), "_")
	if !hasAlnum || len(canonical) < MinNicknameLength {
		return "", fmt.Errorf("canonical nickname must contain at least %d alphanumeric characters", MinNicknameLength)
	}
	return canonical, nil
}
