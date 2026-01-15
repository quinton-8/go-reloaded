package functions

import (
	"strings"
)

func Punctuations(content string) string {
	punctuations := ",.?!;:"

	inputRunes := []rune(content)

    var result []rune

	for i := 0; i < len(inputRunes); i++ {
		char := inputRunes[i]

		if strings.ContainsRune(punctuations, char) {
			if len(result) > 0 && result[len(result)-1] == ' ' {
				result = result[:len(result)-1]
			}
			result = append(result, char)
			if i+1 < len(inputRunes) {
				nextChar := inputRunes[i+1]

				if nextChar != ' ' && !strings.ContainsRune(punctuations, nextChar) {
					result = append(result, ' ')
				}
			}
		} else {
			result = append(result, char)
		}
	}
	return string(result)
}

func SingleQuote(content string) string {
	inputRunes := []rune(content)
	var result []rune

	quoteCount := 0

	for i := 0; i < len(inputRunes); i++ {
		char := inputRunes[i]
		if char == '\'' {
			quoteCount++

			if quoteCount%2 != 0 {
				result = append(result, char)
				for i+1 < len(inputRunes) && inputRunes[i+1] == ' ' {
					i++
				}
			} else {
				for len(result) > 0 && inputRunes[len(result)-1] == ' ' {
					result = result[:len(result)-1]
				}
				result = append(result, char)
			}
		} else {
			result = append(result, char)

		}
	}
	return string(result)
}