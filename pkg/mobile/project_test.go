package mobile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStandaloneProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Calc")
	if err := NewProject(dir); err != nil {
		t.Fatal(err)
	}
	if err := NewProject(dir); err == nil {
		t.Fatal("overwrote existing project")
	}
	p, err := OpenProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Check(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args        []string
		target, ext string
	}{
		{[]string{"android", "arm64"}, "android/arm64", ".so"},
		{[]string{"android", "amd64"}, "android/amd64", ".so"},
		{[]string{"ios", "simulator"}, "ios/simulator-arm64", ".a"},
		{[]string{"ios", "device"}, "ios/arm64", ".a"},
	} {
		target, _, ext, err := p.target(tc.args)
		if err != nil || target != tc.target || ext != tc.ext {
			t.Errorf("%v: %s %s %v", tc.args, target, ext, err)
		}
	}
	if _, _, _, err := p.target([]string{"ios", "bad"}); err == nil {
		t.Fatal("invalid target")
	}
	if err := os.WriteFile(p.Sources[0], []byte("begin (*oops"), 0644); err != nil {
		t.Fatal(err)
	}
	if p.Check() == nil {
		t.Fatal("accepted invalid source")
	}
}
func TestProjectValidation(t *testing.T) {
	d := t.TempDir()
	if _, err := OpenProject(d); err == nil {
		t.Fatal("explicit missing manifest fell back to vocab")
	}
	for _, bad := range []string{
		`{}`, `{"name":"../X","sources":["a.klx"],"exports":["ok"]}`,
		`{"name":"X","sources":["../a.klx"],"exports":["ok"]}`,
		`{"name":"X","sources":["a.klx","./a.klx"],"exports":["ok"]}`,
		`{"name":"X","sources":["a.klx"],"exports":["ok","ok"]}`,
		`{"name":"X","sources":["a.klx"],"exports":["ok"],"typo":1}`,
		`{"name":"X","sources":["a.klx"],"exports":["ok"]} {}`,
	} {
		if err := os.WriteFile(filepath.Join(d, "mobile.json"), []byte(bad), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenProject(d); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
