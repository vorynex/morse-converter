package service

import (
	"strings"

	"github.com/Yandex-Practicum/morse-converter/pkg/morse"
)

func Process(data string) (string, error) {
	trimmed := strings.TrimSpace(data)
	if trimmed == "" {
		return "", nil
	}

	isMorse := true
	for _, ch := range trimmed {
		if ch != '.' && ch != '-' && ch != ' ' && ch != '\n' && ch != '\r' && ch != '\t' {
			isMorse = false
			break
		}
	}

	if isMorse {
		result := morse.ToText(trimmed)
		return result, nil
	}

	result := morse.ToMorse(trimmed)
	return result, nil
}