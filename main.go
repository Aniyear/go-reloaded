package main

import (
	"fmt"
	processor "go-reloaded/processor"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	isFileTxt := filepath.Ext(outputFile)
	if isFileTxt != ".txt" {
		fmt.Println("Error, choose another file name!")
		return
	} 

	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error when reading a file:", err)
		return
	}
	text := string(content)

	processedText := processor.ProcessText(text)

	err = os.WriteFile(outputFile, []byte(processedText), 0o644)
	if err != nil {
		fmt.Println("Error when writing a file.", err)
		return
	}

	fmt.Println("Job is done. You can check the file named", outputFile)
}
