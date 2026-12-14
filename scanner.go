package main

import (
	"bufio"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type Match struct {
	File string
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
			matches = append(matches, Match{File: path, Line: lineNum, Text: line})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}

func ScanDir(ctx context.Context, root, pattern string, workers int) ([]Match, error) {
	if workers <= 0 {
		workers = 4
	}

	jobs := make(chan string, 64)
	results := make(chan []Match, 64)
	errs := make(chan error, 1)

	var walkErr error
	go func() {
		defer close(jobs)
		walkErr = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if d.IsDir() {
				return nil
			}
			select {
			case jobs <- path:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case path, ok := <-jobs:
					if !ok {
						return
					}
					matches, err := ScanFile(path, pattern)
					if err != nil {
						select {
						case errs <- err:
						default:
						}
						continue
					}
					if len(matches) > 0 {
						select {
						case results <- matches:
						case <-ctx.Done():
							return
						}
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var allMatches []Match
	for fileMatches := range results {
		allMatches = append(allMatches, fileMatches...)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if walkErr != nil {
		return nil, walkErr
	}
	select {
	case err := <-errs:
		return nil, err
	default:
	}

	sort.Slice(allMatches, func(i, j int) bool {
		if allMatches[i].File == allMatches[j].File {
			return allMatches[i].Line < allMatches[j].Line
		}
		return allMatches[i].File < allMatches[j].File
	})

	return allMatches, nil
}
