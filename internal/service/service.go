package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("empty input")
var ErrUnknownInput = errors.New("unknown input type")

func Convert(data string) (string, error) {
	data = strings.TrimSpace(data)
	if data == "" {
		return "", ErrEmptyInput
	}

	if isMorse(data) {
		return morse.ToText(data), nil
	}

	if isText(data) {
		return morse.ToMorse(data), nil
	}

	return "", ErrUnknownInput
}

func isMorse(data string) bool {
	for _, r := range data {
		switch r {
		case '.', '-', ' ', '\n', '\r', '\t':
			continue
		default:
			return false
		}
	}

	return true
}

func isText(data string) bool {
	for _, r := range data {
		if r == '\n' || r == '\r' || r == '\t' {
			continue
		}
		if r == ' ' {
			continue
		}
		if morse.RuneToMorse(r) == "" {
			return false
		}
	}

	return true
}