package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	inp := strings.TrimSpace(input)
	if inp == "" {
		return "", errors.New("empty input")
	}

	if strings.ContainsAny(inp, ".-") && !strings.ContainsAny(inp, "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдеёжзийклмнопрстуфхцчшщъыьэюя") {
		return morse.ToText(inp), nil
	}

	return morse.ToMorse(inp), nil
}
