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
		cnt := runes[i]

		if cnt == 'A' || cnt == 'a' {
			if i > 0 && i+2 < len(runes) && runes[i-1] == ' ' && runes[i+1] == ' ' {
				nextChar := runes[i+2]
				if nextChar == 'A' || nextChar == 'E' || nextChar == 'I' || nextChar == 'O' || nextChar == 'U' || nextChar == 'H' ||
				   nextChar == 'a' || nextChar == 'e' || nextChar == 'i' || nextChar == 'o' || nextChar == 'u' || nextChar == 'h' {
					
					result = append(result, cnt)
					result = append(result, 'n')
				} else {
					result = append(result, cnt)
				}
			} else if i == 0 && i+2 < len(runes) && runes[i+1] == ' ' {
				nextChar := runes[i+2]
				if nextChar == 'A' || nextChar == 'E' || nextChar == 'I' || nextChar == 'O' || nextChar == 'U' || nextChar == 'H' ||
				   nextChar == 'a' || nextChar == 'e' || nextChar == 'i' || nextChar == 'o' || nextChar == 'u' || nextChar == 'h' {
					
					result = append(result, cnt)
					result = append(result, 'n')
				} else {
					result = append(result, cnt)
				}
			} else {
				result = append(result, cnt)
			}
		} else {
			result = append(result, cnt)
		}
	}
	return string(result)
}
