package stdlib

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkJsonReadFile(b *testing.B) {
	path := filepath.Join(b.TempDir(), "record.json")
	data := []byte(`{"text":"` + strings.Repeat("a", 65536) + `"}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := JsonReadFile(path); err != nil {
			b.Fatal(err)
		}
	}
}

func TestJSONFileAndArray(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if _, err := JsonReadFile(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file: %v", err)
	}
	if err := os.WriteFile(path, []byte("["), 0600); err != nil {
		t.Fatal(err)
	}
	var syntax *json.SyntaxError
	if _, err := JsonReadFile(path); !errors.As(err, &syntax) {
		t.Fatalf("malformed file: %v", err)
	}
	RegisterEmbedded(path, `["ok",42,2.5,true,null,{},[]]`)
	value, err := JsonReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	arr := value.([]any)
	if JsonArrayLen(arr) != 7 {
		t.Fatal(arr)
	}
	for i, want := range []string{"ok", "42", "2.5", "true", "", "", "", ""} {
		if got := JsonArrayGetString(arr, int64(i)); got != want {
			t.Errorf("index %d got %q, want %q", i, got, want)
		}
	}
	if JsonArrayGetString(arr, -1) != "" || JsonArrayGetString(nil, 0) != "" {
		t.Fatal("invalid index")
	}
}
