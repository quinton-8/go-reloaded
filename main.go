package main

import (
	"fmt"
	"go-reloaded/functions"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Error")
		os.Exit(1)
	}
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	bytes, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error")
	}
	content := string(bytes)
	hexContent := functions.HexCode(content)
	binContent := functions.BinCode(hexContent)
	upContent := functions.IsUp(binContent)
	lowContent := functions.IsLow(upContent)
	capContent := functions.IsCap(lowContent)
	puncContent := functions.Punctuations(capContent)
	sqContent := functions.SingleQuote(puncContent)
	anContent := functions.An(sqContent)

	os.WriteFile(outputFile, []byte(anContent), 0644)
}
