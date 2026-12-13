package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	filePath := flag.String("file", "", "path to the file to scan")
	pattern := flag.String("pattern", "", "substring to search for")
	flag.Parse()
	
	if *filePath == "" || *pattern == "" {
		fmt.Fprintln(os.Stderr, "usage: trace-cli -file <path> -pattern <text>")
		os.Exit(1)
	}
	matches, err := ScanFile(*filePath, *pattern)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	for _, m := range matches {
		fmt.Printf("%d: %s\n", m.Line, m.Text)
	}
}
