package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestScanFile(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	content := "INFO server started\nERROR disk full\nINFO retrying\nERROR timeout\n"
	if err := os.WriteFile(logPath, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	tests := []struct {
		name    string
		path    string
		pattern string
		want    []Match
		wantErr bool
	}{
		{
			name:    "finds multiple matches with line numbers",
			path:    logPath,
			pattern: "ERROR",
			want: []Match{
				{File: logPath, Line: 2, Text: "ERROR disk full"},
				{File: logPath, Line: 4, Text: "ERROR timeout"},
			},
		},
		{
			name:    "returns nil slice when pattern not found",
			path:    logPath,
			pattern: "WARN",
			want:    nil,
		},
		{
			name:    "returns error for missing file",
			path:    filepath.Join(dir, "missing.log"),
			pattern: "ERROR",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ScanFile(tc.path, tc.pattern)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ScanFile() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ScanFile() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestScanDir(t *testing.T) {
	root := t.TempDir()
	subDir := filepath.Join(root, "nested")
	if err := os.MkdirAll(subDir, 0o750); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}

	rootLog := filepath.Join(root, "a.log")
	nestedLog := filepath.Join(subDir, "b.log")

	if err := os.WriteFile(rootLog, []byte("INFO ok\nERROR root failure\n"), 0o600); err != nil {
		t.Fatalf("failed to write a.log: %v", err)
	}
	if err := os.WriteFile(nestedLog, []byte("ERROR nested failure\nINFO done\n"), 0o600); err != nil {
		t.Fatalf("failed to write b.log: %v", err)
	}

	tests := []struct {
		name    string
		root    string
		pattern string
		workers int
		want    []Match
		wantErr bool
	}{
		{
			name:    "scans root and nested files concurrently",
			root:    root,
			pattern: "ERROR",
			workers: 4,
			want: []Match{
				{File: rootLog, Line: 2, Text: "ERROR root failure"},
				{File: nestedLog, Line: 1, Text: "ERROR nested failure"},
			},
		},
		{
			name:    "returns nil when pattern matches nothing",
			root:    root,
			pattern: "PANIC",
			workers: 2,
			want:    nil,
		},
		{
			name:    "returns error for missing root directory",
			root:    filepath.Join(root, "does-not-exist"),
			pattern: "ERROR",
			workers: 2,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ScanDir(context.Background(), tc.root, tc.pattern, tc.workers)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ScanDir() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ScanDir() = %+v, want %+v", got, tc.want)
			}
		})
	}

	t.Run("returns context.Canceled when context is canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := ScanDir(ctx, root, "ERROR", 4)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ScanDir() error = %v, want %v", err, context.Canceled)
		}
	})
}

func BenchmarkScanDir(b *testing.B) {
	root := b.TempDir()
	lineBlock := "INFO request handled ok\nWARN slow query detected\nERROR connection reset by peer\n"
	payload := []byte(strings.Repeat(lineBlock, 100))

	for i := 0; i < 40; i++ {
		path := filepath.Join(root, fmt.Sprintf("service_%02d.log", i))
		if err := os.WriteFile(path, payload, 0o600); err != nil {
			b.Fatalf("failed to seed benchmark file: %v", err)
		}
	}

	b.ResetTimer()

	for _, workers := range []int{1, 4, 8} {
		b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if _, err := ScanDir(context.Background(), root, "ERROR", workers); err != nil {
					b.Fatalf("ScanDir() failed: %v", err)
				}
			}
		})
	}
}
