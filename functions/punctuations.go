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
				for len(result) > 0 && result[len(result)-1] == ' ' {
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

func An(content string) string {
	runes := []rune(content)
	var result []rune

	for i := 0; i < len(runes); i++ {
		if i+2 <= len(runes) {
			if (content[i] == 'A' || content[i] == 'a') && content[i-1] == ' ' && content[i+1] == ' ' && (content[i+2] == 'a' || content[i+2] == 'e' || content[i+2] == 'i' || content[i+2] == 'o' || content[i+2] == 'u' || content[i+2] == 'h' || content[i+2] == 'A' || content[i+2] == 'E' || content[i+2] == 'I' || content[i+2] == 'O' || content[i+2] == 'U' || content[i+2] == 'H') {
				result = append(result, rune(content[i]))
				result = append(result, 'n')
			} else {
				result = append(result, rune(content[i]))
			}
		}
	}
	return string(result)
}
