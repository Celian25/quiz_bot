package utils

import (
	"fmt"
	"strings"
)

func ParseNewQuestion(msg string) (question string, answer string, err error) {
	input := strings.Split(msg, "?")
	if len(input) != 2 {
		return "", "", fmt.Errorf("invalid input %v", input)
	}

	for i, value := range input {
		input[i] = strings.TrimSpace(value)
	}

	return input[0], input[1], nil
}
