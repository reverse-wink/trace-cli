package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	file := flag.String("file", "", "path to file to scan")
	dir := flag.String("dir", "", "path to directory to scan recursively")
	pattern := flag.String("pattern", "", "substring to search for")
	workers := flag.Int("workers", 4, "number of concurrent worker goroutines")
	flag.Parse()

	if *pattern == "" || (*file == "" && *dir == "") {
		fmt.Fprintln(os.Stderr, "usage: trace-cli (-file <path> | -dir <path>) -pattern <text> [-workers <n>]")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var (
		matches []Match
		err     error
	)
	if *dir != "" {
		matches, err = ScanDir(ctx, *dir, *pattern, *workers)
	} else {
		matches, err = ScanFile(*file, *pattern)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	for _, m := range matches {
		if *dir != "" {
			fmt.Printf("%s:%d: %s\n", m.File, m.Line, m.Text)
		} else {
			fmt.Printf("%d: %s\n", m.Line, m.Text)
		}
	}
}
