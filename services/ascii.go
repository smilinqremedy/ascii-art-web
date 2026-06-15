package services

import (
	"errors"
	"strings"
)

func GenerateASCII(input string, banner string) (string, error) {

	font, err := LoadBanner(banner)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(font), "\n")

	var result strings.Builder

	for _, char := range input {

		if char < 32 || char > 126 {
			return "", errors.New("unsupported character")
		}

		index := (int(char) - 32) * 9

		for i := 0; i < 8; i++ {

			if index+i >= len(lines) {
				return "", errors.New("corrupted banner")
			}

			result.WriteString(lines[index+i])
			result.WriteString("\n")
		}
	}

	return result.String(), nil
}