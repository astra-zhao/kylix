package mobile

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"kylix/pkg/compiler"
	"kylix/pkg/llvmgen"
)

// Project is a standalone native library, independent of apps/vocab.
type Project struct {
	Name    string   `json:"name"`
	Sources []string `json:"sources"`
	Exports []string `json:"exports"`
	root    string
}

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9]*$`)

const starter = `program MobileCore;

[Export('core_add')]
function CoreAdd(a: Integer; b: Integer): Integer;
begin
  result := a + b;
end;

begin
end.
`

func NewProject(dir string) error {
	name := filepath.Base(filepath.Clean(dir))
	if !identifier.MatchString(name) {
		return fmt.Errorf("project directory name must match %s", identifier)
	}
	data, err := json.MarshalIndent(Project{Name: name, Sources: []string{"core.klx"}, Exports: []string{"core_add"}}, "", "  ")
	if err != nil {
		return err
	}
	if err = os.Mkdir(dir, 0755); err != nil {
		return err
	}
	for _, f := range []struct{ name, text string }{
		{"mobile.json", string(data) + "\n"}, {"core.klx", starter}, {".gitignore", "/build/\n"},
		{"core.h", "#pragma once\n#include <stdint.h>\n#ifdef __cplusplus\nextern \"C\" {\n#endif\nint64_t core_add(int64_t a, int64_t b);\n#ifdef __cplusplus\n}\n#endif\n"},
	} {
		if err = os.WriteFile(filepath.Join(dir, f.name), []byte(f.text), 0644); err != nil {
			return err
		}
	}
	return nil
}

// OpenProject only falls back to vocab if no project was explicitly requested
// and no manifest exists in the current directory.
func OpenProject(dir string) (*Project, error) {
	explicit := dir != ""
	if !explicit {
		dir = "."
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(root, "mobile.json")
	data, err := os.ReadFile(path)
	if !explicit && os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p Project
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("%s: unexpected trailing data", path)
	}
	if !identifier.MatchString(p.Name) || len(p.Sources) == 0 || len(p.Exports) == 0 {
		return nil, fmt.Errorf("%s: expected an identifier name, sources and exports", path)
	}
	p.root = root
	seen := map[string]bool{}
	for i, file := range p.Sources {
		if !filepath.IsLocal(file) || filepath.Ext(file) != ".klx" || seen[filepath.Clean(file)] {
			return nil, fmt.Errorf("invalid or duplicate project source %q", file)
		}
		seen[filepath.Clean(file)] = true
		p.Sources[i] = filepath.Join(root, file)
	}
	for _, sym := range p.Exports {
		if !identifier.MatchString(sym) || seen[sym] {
			return nil, fmt.Errorf("invalid or duplicate export %q", sym)
		}
		seen[sym] = true
	}
	return &p, nil
}

func (p *Project) Check() error {
	r, err := compiler.CheckProject(p.Sources)
	if err != nil {
		return err
	}
	if !r.Success {
		var errors []string
		for _, d := range r.Diagnostics {
			errors = append(errors, fmt.Sprintf("%s:%d:%d: %s: %s", d.File, d.Line, d.Column, d.Code, d.Message))
		}
		return fmt.Errorf("%s", strings.Join(errors, "\n"))
	}
	return nil
}

func (p *Project) target(args []string) (string, string, string, error) {
	if len(args) == 1 && args[0] == "host" {
		ext := ".so"
		switch runtime.GOOS {
		case "darwin":
			ext = ".dylib"
		case "windows":
			ext = ".dll"
		}
		return "", "host", ext, nil
	}
	if len(args) == 2 {
		switch args[0] {
		case "android":
			abi, err := parseAndroidABI(args[1])
			return abi.Target, filepath.Join("android", abi.JniDir), ".so", err
		case "ios":
			kind, err := parseIosKind(args[1])
			return kind.Target, filepath.Join("ios", kind.Name), ".a", err
		}
	}
	return "", "", "", fmt.Errorf("expected host, android amd64|arm64, or ios simulator|device")
}

// Build verifies the new library before replacing the last good output.
func (p *Project) Build(args []string, w io.Writer) error {
	target, folder, ext, err := p.target(args)
	if err != nil {
		return err
	}
	if ext == ".a" && runtime.GOOS != "darwin" {
		return llvmgen.IosHostError()
	}
	if err = p.Check(); err != nil {
		return err
	}
	out := filepath.Join(p.root, "build", folder)
	if err = os.MkdirAll(out, 0755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(out, ".build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	name := "lib" + p.Name + ext
	lib := filepath.Join(tmp, name)
	opts := llvmgen.CompileOpts{Shared: true, Target: target}
	if ext == ".dylib" {
		opts.DarwinInstallName = "@rpath/" + name
	}
	if err = compileLLVM(p.Sources, lib, opts); err != nil {
		return err
	}
	if err = p.verify(lib, target); err != nil {
		return err
	}
	dest := filepath.Join(out, name)
	if err = os.Rename(lib, dest); err != nil {
		return err
	}
	fmt.Fprintln(w, dest)
	return nil
}

func (p *Project) verify(lib, target string) error {
	found := map[string]bool{}
	if strings.HasPrefix(target, "android/") || target == "" && runtime.GOOS == "linux" {
		names, err := elfFunctions(lib, target)
		if err != nil {
			return err
		}
		for _, name := range names {
			found[name] = true
		}
	} else {
		blob, err := nmDefined(lib)
		if err != nil {
			return err
		}
		for _, line := range strings.Split(blob, "\n") {
			parts := strings.Fields(line)
			if len(parts) >= 2 && parts[len(parts)-2] == "T" {
				sym := parts[len(parts)-1]
				if runtime.GOOS == "darwin" {
					sym = strings.TrimPrefix(sym, "_")
				}
				found[sym] = true
			}
		}
	}
	for _, sym := range p.Exports {
		if !found[sym] {
			return fmt.Errorf("missing exported function %s", sym)
		}
	}
	return nil
}
