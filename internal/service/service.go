package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorseString(inputData string) bool {
	prepareString := strings.TrimSpace(inputData)

	if prepareString == "" {
		return false
	}

	for _, ch := range inputData {
		if ch != '.' && ch != '-' && ch != ' ' {
			return false
		}
	}

	return strings.ContainsAny(inputData, ".-")
}

func StringConvector(inputData string) (string, error) {
	if strings.TrimSpace(inputData) == "" {
		return "", errors.New("input data must be set")
	}

	if isMorseString(inputData) {
		return morse.ToText(inputData), nil
	}

	return morse.ToMorse(inputData), nil
}
