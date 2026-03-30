package service

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var (
	ErrEmptyInput       = errors.New("empty input")
	ErrInvalidMorse     = errors.New("invalid morse input")
	ErrUnsupportedText  = errors.New("unsupported text input")
)

// Convert automatically determines whether the provided string contains
// plain text or Morse code and converts it into the opposite representation.
func Convert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", ErrEmptyInput
	}

	if isMorse(trimmed) {
		normalized := normalizeMorse(trimmed)
		if err := validateMorse(normalized); err != nil {
			return "", err
		}
		return morse.ToText(normalized), nil
	}

	normalized := normalizeText(trimmed)
	if err := validateText(normalized); err != nil {
		return "", err
		}

	return textToMorse(normalized), nil
}

func isMorse(input string) bool {
	hasSignal := false

	for _, r := range input {
		switch r {
		case '.', '-', ' ', '\n', '\r', '\t':
			if r == '.' || r == '-' {
				hasSignal = true
			}
		default:
			return false
		}
	}

	return hasSignal
}

func normalizeMorse(input string) string {
	replacer := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ")
	return strings.TrimSpace(replacer.Replace(input))
}

func normalizeText(input string) string {
	return strings.Join(strings.Fields(input), " ")
}

func validateMorse(input string) error {
	for _, word := range strings.Split(input, "   ") {
		if strings.TrimSpace(word) == "" {
			continue
		}

		for _, token := range strings.Fields(word) {
			if morse.MorseToRune(token) == rune(0) {
				return fmt.Errorf("%w: %s", ErrInvalidMorse, token)
			}
		}
	}

	return nil
}

func validateText(input string) error {
	for _, r := range input {
		if unicode.IsSpace(r) {
			continue
		}

		if morse.RuneToMorse(unicode.ToUpper(r)) == "" {
			return fmt.Errorf("%w: %q", ErrUnsupportedText, string(r))
		}
	}

	return nil
}

func textToMorse(input string) string {
	words := strings.Fields(input)
	converted := make([]string, 0, len(words))

	for _, word := range words {
		converted = append(converted, morse.ToMorse(word))
	}

	return strings.Join(converted, "   ")
}
