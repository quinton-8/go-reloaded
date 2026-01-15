package functions

import (
	"strconv"
	"strings"
)

func IsUp(content string) string {
	for {
		tagIndex := strings.Index(content, "(up")
		if tagIndex == -1 {
			break
		}

		closingIndex := strings.Index(content[tagIndex:], ")") + tagIndex
		tagBody := content[tagIndex+1 : closingIndex]

		numToChange := 1
		if strings.Contains(tagBody, ",") {
			parts := strings.Split(tagBody, ",")
			numStr := strings.TrimSpace(parts[1])
			num, _ := strconv.Atoi(numStr)
			numToChange = num
		}

		beforeTag := strings.Fields(content[:tagIndex])

		if numToChange > len(beforeTag) {
			numToChange = len(beforeTag)
		}

		startAt := len(beforeTag) - numToChange
		for i := startAt; i < len(beforeTag); i++ {
			beforeTag[i] = strings.ToUpper(beforeTag[i])
		}

		newBeforeTag := strings.Join(beforeTag, " ")
		afterTag := content[closingIndex+1:]
		content = newBeforeTag + afterTag
	}
	return content
}

func IsLow(content string) string {
	for {
		tagIndex := strings.Index(content, "(low")
		if tagIndex == -1 {
			break
		}

		closingIndex := strings.Index(content[tagIndex:], ")") + tagIndex
		tagBody := content[tagIndex+1 : closingIndex]

		numToChange := 1
		if strings.Contains(tagBody, ",") {
			parts := strings.Split(tagBody, ",")
			numStr := strings.TrimSpace(parts[1])
			num, _ := strconv.Atoi(numStr)
			numToChange = num
		}

		beforeTag := strings.Fields(content[:tagIndex])

		if numToChange > len(beforeTag) {
			numToChange = len(beforeTag)
		}

		startAt := len(beforeTag) - numToChange
		for i := startAt; i < len(beforeTag); i++ {
			beforeTag[i] = strings.ToLower(beforeTag[i])
		}

		newBeforeTag := strings.Join(beforeTag, " ")
		afterTag := content[closingIndex+1:]
		content = newBeforeTag + afterTag
	}
	return content
}

func IsCap(content string) string {
	for {
		tagIndex := strings.Index(content, "(cap")
		if tagIndex == -1 {
			break
		}

		closingIndex := strings.Index(content[tagIndex:], ")") + tagIndex
		tagBody := content[tagIndex+1 : closingIndex]

		numToChange := 1
		if strings.Contains(tagBody, ",") {
			parts := strings.Split(tagBody, ",")
			numStr := strings.TrimSpace(parts[1])
			num, _ := strconv.Atoi(numStr)
			numToChange = num
		}

		beforeTag := strings.Fields(content[:tagIndex])

		if numToChange > len(beforeTag) {
			numToChange = len(beforeTag)
		}

		startAt := len(beforeTag) - numToChange
		for i := startAt; i < len(beforeTag); i++ {
			beforeTag[i] = strings.Title(beforeTag[i])
		}

		newBeforeTag := strings.Join(beforeTag, " ")
		afterTag := content[closingIndex+1:]
		content = newBeforeTag + afterTag
	}
	return content
}
