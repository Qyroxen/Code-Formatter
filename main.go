package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: code-formatter <file> [tabs|spaces]")
		os.Exit(1)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	mode := "tabs"
	if len(os.Args) > 2 {
		mode = os.Args[2]
	}
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		indent := 0
		for _, c := range line {
			if c == ' ' {
				indent++
			} else if c == '\t' {
				indent += 4
			} else {
				break
			}
		}
		content := strings.TrimSpace(line)
		if content == "" {
			lines[i] = ""
			continue
		}
		switch mode {
		case "spaces":
			lines[i] = strings.Repeat("    ", indent/4) + content
		default:
			lines[i] = strings.Repeat("\t", indent/4) + content
		}
	}
	fmt.Print(strings.Join(lines, "\n"))
}
