package functions

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func isHexDigit(r rune) bool {
	return unicode.IsDigit(r) || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F'
}

func isBin(r rune) bool {
	return r == '1' || r == '0'
}

func isUp(r rune) bool {
	return r >= 'a' && r <= 'z'
}

func HexCode(content string) string {
	//content := string(bytes)
	for {
		hexTagIndex := strings.Index(content, "(hex)")
		if hexTagIndex == -1 {
			break
		}

		endIndex := hexTagIndex
		if hexTagIndex > 0 && content[hexTagIndex-1] == ' ' || content[hexTagIndex-1] == '\t' {
			endIndex = hexTagIndex - 1
		}
		startIndex := endIndex

		for startIndex > 0 {
			prevChar := rune(content[startIndex-1])

			if isHexDigit(prevChar) {
				startIndex--
			} else {
				break
			}
		}

		if startIndex == endIndex {
			content = strings.Replace(content, "hex", "", 1)
			continue
		}

		hexStr := content[startIndex:endIndex]
		decimalValue, _ := strconv.ParseInt(hexStr, 16, 64)
		decimalStr := fmt.Sprintf("%d", decimalValue)

		part1 := content[:startIndex]
		part2 := content[hexTagIndex+5:]

		content = part1 + decimalStr + part2
	}
	return content
}

func BinCode(content string) string {
	for {
		binTagIndex := strings.Index(content, "(bin)")
		if binTagIndex == -1 {
			break
		}

		endIndex := binTagIndex
		if binTagIndex > 0 && content[binTagIndex-1] == ' ' || content[binTagIndex-1] == '\t' {
			endIndex = binTagIndex - 1
		}
		startIndex := endIndex

		for startIndex > 0 {
			prevChar := rune(content[startIndex-1])

			if isBin(prevChar) {
				startIndex--
			} else {
				break
			}
		}

		if startIndex == endIndex {
			content = strings.Replace(content, "(bin)", "", 1)
			continue
		}

		binStr := content[startIndex:endIndex]
		decimalValue, _ := strconv.ParseInt(binStr, 2, 64)
		decimalStr := fmt.Sprintf("%d", decimalValue)

		part1 := content[:startIndex]
		part2 := content[binTagIndex+5:]

		content = part1 + decimalStr + part2
	}
	return content
}
