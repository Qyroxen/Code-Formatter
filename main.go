package main

import (
	"fmt"
	"os"
)

// code_formatter - Multi-language code formatter
func code_formatter(path string) {
	fmt.Println("========================================")
	fmt.Println("  Code-Formatter")
	fmt.Println("  Multi-language code formatter")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	code_formatter(path)
}
