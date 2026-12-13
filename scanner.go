package main

import (
	"bufio"
	"os"
	"strings"
)

type Match struct {
	Line int
	Text string
}

func ScanFile(path string, pattern string) ([]Match, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var matches []Match
	lineNum := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		// runs once per line
		lineNum = lineNum + 1
		line := scanner.Text()
		if strings.Contains(line, pattern) {
			matches = append(matches, Match{Line: lineNum, Text: line})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}
