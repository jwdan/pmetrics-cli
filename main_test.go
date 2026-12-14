package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePrompt(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseArgsTopAfterDir(t *testing.T) {
	dir, top, err := parseArgs([]string{"prompts", "--top", "3"})
	if err != nil {
		t.Fatal(err)
	}
	if dir != "prompts" || top != 3 {
		t.Fatalf("dir = %q, top = %d", dir, top)
	}
}

func TestRunSortsByRepetition(t *testing.T) {
	dir := t.TempDir()
	writePrompt(t, dir, "a.txt", "one two three")
	writePrompt(t, dir, "b.txt", "same same same")
	var out, errOut bytes.Buffer
	code := run([]string{dir, "--top", "1"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, errOut.String())
	}
	text := out.String()
	if !strings.Contains(text, "b.txt") {
		t.Fatalf("output missing top prompt: %s", text)
	}
	if strings.Contains(text, "a.txt") {
		t.Fatalf("output should be limited to one row: %s", text)
	}
}

func TestRunRejectsZeroTop(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"prompts", "--top", "0"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "positive integer") {
		t.Fatalf("stderr = %s", errOut.String())
	}
}

func TestRunRejectsNegativeTop(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"prompts", "--top", "-1"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "positive integer") {
		t.Fatalf("stderr = %s", errOut.String())
	}
}

func TestRunMissingDirectory(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "missing prompts directory") {
		t.Fatalf("stderr = %s", errOut.String())
	}
}

func TestRunEmptyDirectory(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	code := run([]string{dir}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "no prompt files") {
		t.Fatalf("stderr = %s", errOut.String())
	}
}
