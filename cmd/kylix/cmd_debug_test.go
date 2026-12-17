package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDebugRejectsInvalidFlags(t *testing.T) {
	for _, flags := range [][]string{{"--build-only", ""}, {"--port", "65536"}, {"--break", "0"}, {"--headless", "--break", "1"}, {"--headless", "--build-only", "out"}, {"--break", "5", "--build-only", "out"}} {
		if got := runDebug(append(flags, "main.klx")); got != 2 {
			t.Errorf("flags %v: got %d", flags, got)
		}
	}
}

func TestDebugPreservesExistingOutput(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "app")
	if err := os.WriteFile(dest, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := runDebug([]string{"--build-only", dest, "main.klx"}); got != 2 {
		t.Fatal(got)
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "original" {
		t.Fatal("output changed")
	}
}
