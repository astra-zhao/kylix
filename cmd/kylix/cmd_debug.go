package main

import (
	"flag"
	"fmt"
	"kylix/pkg/compiler"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func cmdDebug(args []string) {
	if rc := runDebug(args); rc != 0 {
		os.Exit(rc)
	}
}

// Keep cleanup in this frame so both build and debugger failures run defers.
func runDebug(args []string) int {
	fs := flag.NewFlagSet("debug", flag.ContinueOnError)
	headless := fs.Bool("headless", false, "Run dlv in headless mode (for IDE attach)")
	port := fs.Int("port", 2345, "Port for headless mode")
	output := fs.String("build-only", "", "Write a debug executable to this path without starting Delve")
	line := fs.Int("break", 0, "Set an initial breakpoint on this 1-based source line")
	keepGo := fs.Bool("keep", false, "Keep generated .go file after exit")
	fs.Usage = func() {
		fmt.Printf(`USAGE: kylix debug [options] <file.klx>

Compile a Kylix file and launch the Delve debugger (dlv).
Generated Go code includes //line directives so breakpoints set on
the .klx source map back to the right line during stepping.

REQUIREMENTS:
  - Unless --build-only is used, dlv must be installed (https://github.com/go-delve/delve)

EXAMPLES:
  kylix debug --break 5 main.klx
  kylix debug --build-only ./app-debug main.klx
  kylix debug main.klx                  # interactive REPL debugger
  kylix debug --headless --port=2345 main.klx
                                        # listen for IDE attach (VS Code, etc.)

DEBUGGER COMMANDS (interactive mode):
  break <file.klx>:<line>   set breakpoint
  continue / c              run until next breakpoint
  next / n                  step over
  step / s                  step into
  print <var> / p <var>     evaluate expression
  vars                      show local variables
  exit                      quit debugger

OPTIONS:
`)
		fs.PrintDefaults()
		fmt.Println()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Error: exactly one .klx file required")
		fs.Usage()
		return 1
	}
	klxFile, err := filepath.Abs(fs.Arg(0))
	if err != nil || !strings.HasSuffix(klxFile, ".klx") || strings.ContainsAny(klxFile, "\r\n") {
		fmt.Fprintln(os.Stderr, "Error: expected a .klx source path")
		return 2
	}
	if *port < 1 || *port > 65535 {
		fmt.Fprintln(os.Stderr, "Error: port must be 1..65535")
		return 2
	}
	hasLine, hasOutput := false, false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "build-only" {
			hasOutput = true
		}
		if f.Name == "break" {
			hasLine = true
		}
	})
	if hasOutput && *output == "" {
		fmt.Fprintln(os.Stderr, "Error: --build-only requires an output path")
		return 2
	}
	if hasLine && (*line < 1 || *headless || *output != "") || *headless && *output != "" {
		fmt.Fprintln(os.Stderr, "Error: --break requires a positive line; --break, --headless and --build-only are mutually exclusive")
		return 2
	}
	if *output != "" {
		if _, err := os.Lstat(*output); !os.IsNotExist(err) {
			fmt.Fprintln(os.Stderr, "Error: choose a new output path:", *output)
			return 2
		}
	} else if _, err := exec.LookPath("dlv"); err != nil {
		fmt.Fprintln(os.Stderr, "Error: install Delve with go install github.com/go-delve/delve/cmd/dlv@latest or use --build-only")
		return 1
	}
	// Compile to Go (preserve //line directives so breakpoints map back to .klx)
	tmpDir, err := os.MkdirTemp("", "kylix-debug-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if !*keepGo {
		defer os.RemoveAll(tmpDir)
	}

	goFile := filepath.Join(tmpDir, "main.go")
	opts := compiler.Options{
		OutputFile: goFile,
		Verbose:    false,
	}
	result, err := compiler.CompileFile(klxFile, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Compile error: %v\n", err)
		return 1
	}
	if !result.Success {
		printDiagnostics(result.Diagnostics)
		return 1
	}

	// Build a debug binary (-gcflags="all=-N -l" disables optimization & inlining)
	binary := filepath.Join(tmpDir, "kylix-debug-bin")
	if *output != "" {
		binary = *output
	}
	buildCmd := exec.Command("go", "build",
		"-gcflags=all=-N -l",
		"-o", binary,
		goFile,
	)
	buildCmd.Stderr = os.Stderr
	if err := buildCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Build error: %v\n", err)
		return 1
	}

	if *keepGo {
		fmt.Printf("Generated Go: %s\n", goFile)
	}
	if *output != "" {
		fmt.Println(binary)
		return 0
	}
	dlvArgs := []string{"exec", binary}
	if *headless {
		addr := fmt.Sprintf("127.0.0.1:%d", *port)
		dlvArgs = append(dlvArgs, "--headless", "--listen="+addr, "--api-version=2", "--accept-multiclient")
		fmt.Printf("Connect with dlv connect %s or DAP remote attach\n", addr)
	} else if hasLine {
		init := filepath.Join(tmpDir, "breakpoint.dlv")
		if err := os.WriteFile(init, []byte(fmt.Sprintf("break %s:%d\n", klxFile, *line)), 0600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		dlvArgs = append(dlvArgs, "--init="+init)
	}
	dlv := exec.Command("dlv", dlvArgs...)
	dlv.Stdin = os.Stdin
	dlv.Stdout = os.Stdout
	dlv.Stderr = os.Stderr
	if err := dlv.Run(); err != nil {
		// dlv exiting with non-zero is normal (user issued 'exit' etc.)
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "dlv error: %v\n", err)
		return 1
	}
	return 0
}
