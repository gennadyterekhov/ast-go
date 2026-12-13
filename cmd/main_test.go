package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManifestModes(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.go")
	missing := filepath.Join(dir, "missing.go")
	source := "package example\n//line generated.go:100\nimport _ \"example.com/dependency\"\n"
	if err := os.WriteFile(valid, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	input, err := json.Marshal([]string{valid, missing})
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run([]string{"--files-from-stdin"}, bytes.NewReader(input), &output); err == nil || output.Len() != 0 {
		t.Fatalf("batch with missing file returned error %v and output %q", err, output.String())
	}

	if err := run([]string{"--project-files"}, bytes.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Trees  map[string]json.RawMessage
		Errors map[string][]string
		Lines  map[string]map[string]int
	}
	if err := json.NewDecoder(&output).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if len(result.Trees) != 1 || result.Trees[valid] == nil {
		t.Fatalf("unexpected trees: %v", result.Trees)
	}
	if len(result.Errors) != 1 || len(result.Errors[missing]) != 1 || !strings.Contains(result.Errors[missing][0], missing) {
		t.Fatalf("unexpected errors: %v", result.Errors)
	}
	lines := result.Lines[valid]
	if len(result.Lines) != 1 || len(lines) != 1 {
		t.Fatalf("unexpected line map: %v", result.Lines)
	}
	for _, line := range lines {
		if line != 3 {
			t.Errorf("physical import line = %d, want 3", line)
		}
	}
}
