package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestScanFile(t *testing.T) {
	dir := t.TempDir()
	samplePath := filepath.Join(dir, "app.log")
	content := "INFO server started\nERROR disk full\nINFO health ok\nERROR timeout\n"

	if err := os.WriteFile(samplePath, []byte(content), 0644); err != nil {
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
			path:    samplePath,
			pattern: "ERROR",
			want: []Match{
				{Line: 2, Text: "ERROR disk full"},
				{Line: 4, Text: "ERROR timeout"},
			},
			wantErr: false,
		},
		{
			name:    "returns nil slice when pattern not found",
			path:    samplePath,
			pattern: "PANIC",
			want:    nil,
			wantErr: false,
		},
		{
			name:    "returns error for missing file",
			path:    filepath.Join(dir, "missing.log"),
			pattern: "ERROR",
			want:    nil,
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
