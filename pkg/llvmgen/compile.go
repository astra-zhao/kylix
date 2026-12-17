// compile.go — end-to-end LLVM compilation pipeline.
// Kylix source → AST → LLVM IR (.ll) → object (.o) → native binary
package llvmgen

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"kylix/ast"
	"kylix/lexer"
	"kylix/parser"
)

// LLVMPaths holds the LLVM tool locations.
type LLVMPaths struct {
	LLC   string // llc binary path
	Clang string // clang binary path
	Opt   string // opt binary path (optional; IR-level optimization)
}

// FindLLVM looks for llc, clang, and opt in common install locations.
func FindLLVM() (*LLVMPaths, error) {
	searchDirs := []string{
		`C:\LLVM\bin`,                // Windows (CI installs to C:\LLVM, v0.6.2)
		`C:\Program Files\LLVM\bin`,  // Windows (default LLVM installer dir)
		"/opt/homebrew/opt/llvm/bin", // Homebrew ARM
		"/usr/local/opt/llvm/bin",    // Homebrew x86
		"/usr/bin",                   // Linux system
		"/usr/local/bin",
	}
	// v0.6.3: bundled LLVM next to the executable (distribution form B:
	// kylix + llvm/bin + llvm/lib) takes precedence over system installs.
	if exe, err := os.Executable(); err == nil {
		searchDirs = append([]string{filepath.Join(filepath.Dir(exe), "llvm", "bin")}, searchDirs...)
	}

	find := func(name string) string {
		// v0.6.3: bundled LLVM next to the executable (kylix + llvm/bin) has
		// top priority — a self-contained distribution must not pick up a
		// different system clang/llc.
		if exe, err := os.Executable(); err == nil {
			bundled := filepath.Join(filepath.Dir(exe), "llvm", "bin", name)
			if _, err := os.Stat(bundled); err == nil {
				return bundled
			}
		}
		// Try PATH first
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
		for _, dir := range searchDirs {
			p := filepath.Join(dir, name)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
		return ""
	}

	llc := find("llc")
	clang := find("clang")
	opt := find("opt") // optional; only needed for --llvm-opt

	// v0.9.0: llc is optional now — llvm-mingw's native-Windows toolchain
	// (the only practical LLVM for KylixBoot on Windows) ships clang/lld but
	// NO llc/opt; clang's cc1 lowers .ll → object itself. Require clang only;
	// CompileToBinary falls back to `clang -x ir -c` when LLC == "".
	if clang == "" {
		if llc == "" {
			return nil, fmt.Errorf("LLVM toolchain not found: no llc and no clang; install LLVM (brew install llvm or apt install llvm clang)")
		}
		return nil, fmt.Errorf("clang not found; install clang (brew install llvm or apt install clang)")
	}

	return &LLVMPaths{LLC: llc, Clang: clang, Opt: opt}, nil
}

// CompileResult holds the output paths from LLVM compilation.
type CompileResult struct {
	IRFile  string // .ll file
	ObjFile string // .o file
	BinFile string // final native binary
}

// CompileToNative runs the full pipeline:
//  1. Parse Kylix source
//  2. Generate LLVM IR
//  3. llc: .ll → .o
//  4. clang: .o → native binary
func CompileToNative(srcFile, outBin string, llvmPaths *LLVMPaths) (*CompileResult, error) {
	return CompileToNativeOpts(srcFile, outBin, llvmPaths, CompileOpts{})
}

// CompileOpts configures optional codegen parameters (e.g., optimization).
type CompileOpts struct {
	// OptLevel selects LLVM optimization tier: "" / "0" / "1" / "2" / "3" / "s".
	// Empty defaults to -O0 (no optimization).
	OptLevel string

	// DebugInfo (v0.4.5): when true, emit DWARF debug info so LLDB/GDB can
	// resolve function names + source files (kylix build --backend=llvm -g).
	// Implies -O0: optimization reorders/drops instructions, making debug info
	// misleading, so OptLevel is forced to "" when DebugInfo is on.
	DebugInfo bool

	// Target (v0.6.2): cross-compilation target "os/arch" (e.g. "linux/amd64",
	// "windows/amd64", "darwin/arm64"). Empty means the host (runtime.GOOS/GOARCH).
	// Drives the LLVM IR target triple + datalayout, llc codegen, clang link
	// flags and the system-library search. See tripleFor.
	Target string

	// GC (v0.10.0): automatic memory management for user data on the LLVM
	// backend. "" (default) keeps the historical malloc-based, no-free
	// behavior; "boehm" routes user-data allocations through GC_malloc (Boehm
	// conservative GC, zeroed like calloc) and links -lgc. Not supported for
	// the windows target yet (llvm-mingw has no libgc) — CompileToNativeOpts
	// rejects the combination with a clear error.
	GC string

	// Shared (v0.14.0): when true, compile as a shared library (.so / .dylib / .dll).
	// Emits -relocation-model=pic for llc and -shared / -dynamiclib for clang.
	Shared bool
	// DarwinInstallName overrides the temporary output path in a dylib.
	DarwinInstallName string

	// IntermediatesDir (v0.16.0): directory for the .ll / .o / .mem.ll files.
	// Empty keeps the historical location (next to the source, or next to -o
	// when -o is in a different directory). Mobile commands set this to a
	// temp directory so apps/vocab is not littered with compiler output.
	IntermediatesDir string
}

// appendHomebrewLib adds -L + -Wl,-rpath for a Homebrew-installed library on
// macOS (openssl/sqlite/curl). No-op on other platforms or when the dir is
// absent (Linux uses the system default path). v0.6.2.
func appendHomebrewLib(clangArgs *[]string, brewName string) {
	for _, dir := range []string{
		"/opt/homebrew/opt/" + brewName + "/lib", // Homebrew ARM
		"/usr/local/opt/" + brewName + "/lib",    // Homebrew x86
	} {
		if _, err := os.Stat(dir); err == nil {
			*clangArgs = append(*clangArgs, "-L"+dir, "-Wl,-rpath,"+dir)
			return
		}
	}
}

// FindMingwSysroot locates a mingw-w64 sysroot for cross-linking Windows
// targets (v0.7.1 P2). llvm-mingw (mstorsjo/llvm-mingw) layout:
//
//	<root>/bin/{clang, ld.lld, llvm-*}
//	<root>/x86_64-w64-mingw32/{lib, include}   ← CRT + win32 libs (ws2_32…)
//
// Search order: $KYLIX_MINGW_ROOT, an `llvm-mingw/` directory next to the
// kylix executable (matches the bundled-LLVM `llvm/` convention), a
// x86_64-w64-mingw32-* driver found on PATH (→ its parent), then common
// install locations. Returns "" when no sysroot exists.
func FindMingwSysroot() string {
	candidates := []string{}
	if v := os.Getenv("KYLIX_MINGW_ROOT"); v != "" {
		candidates = append(candidates, v)
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "llvm-mingw"))
	}
	// A mingw driver on PATH implies its parent is the llvm-mingw root.
	if p, err := exec.LookPath("x86_64-w64-mingw32-clang"); err == nil {
		candidates = append(candidates, filepath.Dir(filepath.Dir(p)))
	} else if p, err := exec.LookPath("x86_64-w64-mingw32-gcc"); err == nil {
		candidates = append(candidates, filepath.Dir(filepath.Dir(p)))
	}
	home, _ := os.UserHomeDir()
	candidates = append(candidates,
		filepath.Join(home, "llvm-mingw"),
		"/opt/llvm-mingw",
		"/usr/local/llvm-mingw",
	)
	for _, root := range candidates {
		if root == "" {
			continue
		}
		if hasMingwTriplet(root) {
			return root
		}
		// llvm-mingw archives unpack a versioned dir (e.g.
		// llvm-mingw-20260826-ucrt-macos-universal/) — accept one nesting level.
		if entries, err := os.ReadDir(root); err == nil {
			for _, e := range entries {
				if e.IsDir() && hasMingwTriplet(filepath.Join(root, e.Name())) {
					return filepath.Join(root, e.Name())
				}
			}
		}
	}
	return ""
}

// hasMingwTriplet reports whether dir is an llvm-mingw root: it must contain
// the x86_64-w64-mingw32 sysroot (CRT libs + win32 import libs).
func hasMingwTriplet(dir string) bool {
	st, err := os.Stat(filepath.Join(dir, "x86_64-w64-mingw32", "lib"))
	return err == nil && st.IsDir()
}

// rejectIosOffMac stops iOS codegen on a non-macOS host before any file is written.
func rejectIosOffMac(target string) error {
	if target == "" || runtime.GOOS == "darwin" {
		return nil
	}
	tOS, _ := resolveTarget(target)
	if tOS != "ios" {
		return nil
	}
	return IosHostError()
}

// IntermediateBase is the path prefix for .ll / .o files (no extension).
// An explicit dir wins. Otherwise, when -o lives in a different directory
// from the source, intermediates follow -o so a build started in apps/vocab
// does not leave vocab_lib.ll next to the .klx files.
func IntermediateBase(srcFile, outBin, intermediatesDir string) (string, error) {
	name := strings.TrimSuffix(filepath.Base(srcFile), filepath.Ext(srcFile))
	if name == "" {
		name = "kylix"
	}
	if intermediatesDir != "" {
		if err := os.MkdirAll(intermediatesDir, 0o755); err != nil {
			return "", fmt.Errorf("intermediates dir: %w", err)
		}
		return filepath.Join(intermediatesDir, name), nil
	}
	if outBin != "" {
		outDir := filepath.Dir(outBin)
		if outDir == "" {
			outDir = "."
		}
		srcDir := filepath.Dir(srcFile)
		if srcDir == "" {
			srcDir = "."
		}
		absOut, err1 := filepath.Abs(outDir)
		absSrc, err2 := filepath.Abs(srcDir)
		if err1 == nil && err2 == nil && absOut != absSrc {
			if err := os.MkdirAll(outDir, 0o755); err != nil {
				return "", fmt.Errorf("output dir: %w", err)
			}
			outName := strings.TrimSuffix(filepath.Base(outBin), filepath.Ext(outBin))
			if outName == "" {
				outName = name
			}
			return filepath.Join(outDir, outName), nil
		}
	}
	return strings.TrimSuffix(srcFile, filepath.Ext(srcFile)), nil
}

// resolveTarget parses a "os/arch" cross-compile target into (os, arch).
// An empty target means the host platform.
func resolveTarget(target string) (string, string) {
	switch target {
	case "wasm", "wasm32", "wasi", "wasi/wasm32", "wasm/wasm32":
		// v0.15: one wasm32 triple. DOM is not a target.
		return "wasi", "wasm32"
	}
	if target == "" {
		return runtime.GOOS, runtime.GOARCH
	}
	if i := strings.Index(target, "/"); i >= 0 {
		return target[:i], target[i+1:]
	}
	return runtime.GOOS, runtime.GOARCH
}

// tripleFor returns the LLVM target triple + datalayout for an os/arch pair
// (v0.6.2). The IR header carries these so llc produces the right object file;
// previously the triple was hardcoded to arm64-apple-macosx, so cross-compiling
// (or even running the LLVM backend on Linux/Windows) emitted Mach-O objects
// that the platform linker could not read.
func tripleFor(osName, arch string) (triple, datalayout string) {
	switch osName + "/" + arch {
	case "darwin/arm64":
		return "arm64-apple-macosx15.0.0", "e-m:o-i64:64-i128:128-n32:64-S128"
	case "darwin/amd64":
		return "x86_64-apple-macosx15.0.0", "e-m:o-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"
	case "linux/amd64":
		return "x86_64-pc-linux-gnu", "e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"
	case "linux/arm64":
		return "aarch64-unknown-linux-gnu", "e-m:e-i8:8:32-i16:16:32-i64:64-i128:128-n32:64-S128"
	case "windows/amd64":
		// v0.7.1 P2: the mingw environment, not msvc — llc under the msvc
		// triple emits the MSVC stack probe (__chkstk), which no mingw lib
		// provides; the gnu triple emits ___chkstk_ms (compiler-rt, in every
		// llvm-mingw sysroot). Datalayout is identical for both environments.
		return "x86_64-w64-mingw32", "e-m:w-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"
	case "android/arm64":
		// v0.14.0: Android AArch64 (API 30+ default)
		return "aarch64-linux-android30", "e-m:e-i8:8:32-i16:16:32-i64:64-i128:128-n32:64-S128"
	case "android/amd64", "android/x86_64":
		// v0.14.0: Android x86_64 (emulator)
		return "x86_64-linux-android30", "e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"
	case "ios/arm64":
		// v0.14.0: iOS AArch64 (iOS 16+ default)
		return "arm64-apple-ios16.0.0", "e-m:o-i64:64-i128:128-n32:64-S128"
	case "ios/simulator-arm64":
		// v0.14.0: iOS Simulator on Apple Silicon
		return "arm64-apple-ios16.0.0-simulator", "e-m:o-i64:64-i128:128-n32:64-S128"
	case "wasi/wasm32":
		// v0.15: WASI preview1, 32-bit linear memory. Same datalayout clang
		// emits for wasm32-unknown-wasi.
		return "wasm32-unknown-wasi", "e-m:e-p:32:32-p10:8:8-p20:8:8-i64:64-n32:64-S128-ni:1:10:20"
	}
	// Fallback: treat unknown as the arm64 macOS default (backwards compatible).
	return "arm64-apple-macosx15.0.0", "e-m:o-i64:64-i128:128-n32:64-S128"
}

// CompileToNativeOpts compiles with options.
func CompileToNativeOpts(srcFile, outBin string, llvmPaths *LLVMPaths, opts CompileOpts) (*CompileResult, error) {
	// Read and parse source
	src, err := os.ReadFile(srcFile)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", srcFile, err)
	}

	l := lexer.New(string(src))
	p := parser.New(l)
	prog := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		return nil, fmt.Errorf("parse errors: %s", strings.Join(errs, "; "))
	}

	return compileASTWithOpts(prog, srcFile, outBin, llvmPaths, opts)
}

// CompileASTToNative compiles an already-parsed AST to a native binary.
func CompileASTToNative(prog *ast.Program, srcFile, outBin string, llvmPaths *LLVMPaths) (*CompileResult, error) {
	return compileASTWithOpts(prog, srcFile, outBin, llvmPaths, CompileOpts{})
}

// compileASTWithOpts is the shared implementation that honors CompileOpts.
func compileASTWithOpts(prog *ast.Program, srcFile, outBin string, llvmPaths *LLVMPaths, opts CompileOpts) (*CompileResult, error) {
	// v0.10.0 (--gc=boehm): reject unsupported combinations up front, before
	// any IR generation or sysroot probing — llvm-mingw ships no libgc.
	if opts.GC != "" && opts.GC != "boehm" {
		return nil, fmt.Errorf("unsupported --gc value %q (supported: boehm)", opts.GC)
	}
	if opts.GC == "boehm" && strings.HasPrefix(opts.Target, "windows/") {
		return nil, fmt.Errorf("--gc=boehm is not supported for the windows target yet (llvm-mingw has no libgc); build without --gc or target unix")
	}
	if opts.GC == "boehm" && WasiLLVMTarget(opts.Target) {
		return nil, fmt.Errorf("--gc=boehm is not supported for wasm32-wasi (no libgc in the WASI import table); build without --gc")
	}
	// v0.16.0: refuse iOS before any IR/.o/.a is written. A Linux `ar` of an
	// iOS object looks like success and is not a library Xcode can use.
	if err := rejectIosOffMac(opts.Target); err != nil {
		return nil, err
	}
	// -g implies -O0: optimization reorders/drops instructions, making debug
	// info misleading. Force OptLevel off when DebugInfo is on.
	if opts.DebugInfo && opts.OptLevel != "" {
		opts.OptLevel = ""
	}
	// Generate LLVM IR
	ir, err := GenerateWithOpts(prog, srcFile, opts)
	if err != nil {
		return nil, fmt.Errorf("LLVM IR generation: %w", err)
	}

	// v0.4.5 Phase C: run the process-in-LLVM pass pipeline (ConstantFold +
	// DCE) on the generated IR. These are cheap, always-safe IR-text cleanups
	// that reduce IR/binary size for the common -O0 case and run by default
	// (no flag). They are skipped when external opt --O<N> is set, since opt
	// runs LLVM's own (stronger) DCE/mem2reg/etc. passes on the same IR.
	if opts.OptLevel == "" {
		ir = DefaultPassPipeline().Run(ir)
	}

	// Write .ll file. v0.16.0: do not drop intermediates beside the .klx
	// when the output (or an explicit intermediates dir) lives elsewhere.
	base, err := IntermediateBase(srcFile, outBin, opts.IntermediatesDir)
	if err != nil {
		return nil, err
	}
	irFile := base + ".ll"
	if err := os.WriteFile(irFile, []byte(ir), 0644); err != nil {
		return nil, fmt.Errorf("write IR: %w", err)
	}

	// llc: .ll → .o with optional optimization level
	objFile := base + ".o"

	// v0.4.5 Phase C: incremental cache. v0.6.5: checked BEFORE opt/llc so a
	// hit skips both — the key is the pre-opt IR hash (after the in-process DCE
	// above), so any codegen change invalidates. Best-effort: cache failure is
	// non-fatal.
	cacheKey := irCacheKey(ir, opts)
	cachedHit := false
	if store := defaultLLVMCache(); store != nil {
		if cached := store.Get(cacheKey); cached != "" {
			if copyFile(cached, objFile) == nil {
				cachedHit = true
			}
		}
	}

	if !cachedHit {
		// opt: IR-level optimization (mem2reg, inline, loop opts, DCE, etc.).
		// Runs before llc so the optimizer sees pristine IR. Only when an
		// optimization level is requested and the opt binary is available.
		if opts.OptLevel != "" && llvmPaths.Opt != "" {
			optLevel := opts.OptLevel
			if optLevel != "1" && optLevel != "2" && optLevel != "3" {
				optLevel = "2" // clamp s/z/default → O2
			}
			optIRFile := base + ".opt.ll"
			optArgs := []string{"--O" + optLevel, "-disable-verify", irFile, "-o", optIRFile}
			optCmd := exec.Command(llvmPaths.Opt, optArgs...)
			if out, err := optCmd.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("opt failed: %w\n%s", err, out)
			}
			irFile = optIRFile // feed optimized IR to llc
		} else if llvmPaths.Opt != "" {
			// v0.6.5: for the default -O0 build, run mem2reg first (alloca→SSA
			// promotion) so llc sees a much smaller IR. This is the cheapest,
			// safest part of opt -O2 and delivers most of its speedup, without
			// the vtable-load fold risk of full -O2 (v0.5.4).
			memIR := base + ".mem.ll"
			optArgs := []string{"--passes=mem2reg", "-disable-verify", irFile, "-o", memIR}
			if _, err := exec.Command(llvmPaths.Opt, optArgs...).CombinedOutput(); err == nil {
				irFile = memIR
			}
		}

		// v0.5.4: force -O0 when no explicit level — LLVM 22 llc defaults to
		// -O2 (the full optimization pipeline), which mis-optimizes the vtable
		// load sequence (folding obj[0]=vtable-ptr + vtable[idx] into obj[idx*8],
		// corrupting indirect calls). -O0 keeps the IR's explicit load/GEP steps.
		optLevel := opts.OptLevel
		if optLevel == "" {
			optLevel = "0"
		}

		if llvmPaths.LLC != "" {
			llcArgs := []string{"-filetype=obj"}
			switch optLevel {
			case "0", "1", "2", "3":
				llcArgs = append(llcArgs, "-O="+optLevel)
			default:
				llcArgs = append(llcArgs, "-O=2")
			}
			llcArgs = append(llcArgs, "-disable-verify") // v0.6.5: skip IR verification on large modules
			if opts.Shared {
				llcArgs = append(llcArgs, "-relocation-model=pic")
			}
			// v0.6.2: cross-compilation — pin the target so llc honors it even if
			// the IR triple were lost; llc is a multi-target compiler.
			if opts.Target != "" {
				tOS, tArch := resolveTarget(opts.Target)
				triple, _ := tripleFor(tOS, tArch)
				llcArgs = append(llcArgs, "-mtriple="+triple)
			}
			llcArgs = append(llcArgs, "-o", objFile, irFile)
			llcCmd := exec.Command(llvmPaths.LLC, llcArgs...)
			if out, err := llcCmd.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("llc failed: %w\n%s", err, out)
			}
		} else {
			// v0.9.0: no llc (llvm-mingw native Windows) — clang's cc1 lowers
			// the .ll to an object itself (`-x ir` feeds the file as LLVM IR).
			// Driver defaults to -O0, matching the forced llc -O=0 above.
			clangArgs := []string{"-x", "ir", "-c"}
			if opts.Shared {
				clangArgs = append(clangArgs, "-fPIC")
			}
			switch optLevel {
			case "1", "2", "3":
				clangArgs = append(clangArgs, "-O"+optLevel)
			}
			if opts.Target != "" {
				tOS, tArch := resolveTarget(opts.Target)
				triple, _ := tripleFor(tOS, tArch)
				clangArgs = append(clangArgs, "--target="+triple)
			}
			clangArgs = append(clangArgs, "-o", objFile, irFile)
			clangCmd := exec.Command(llvmPaths.Clang, clangArgs...)
			if out, err := clangCmd.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("clang IR compile failed: %w\n%s", err, out)
			}
		}
		// Populate the cache with the freshly-compiled object.
		if store := defaultLLVMCache(); store != nil {
			_ = store.Put(cacheKey, objFile)
		}
	}

	// v0.6.2: cross-compilation target (host default when opts.Target empty).
	// Drives the clang --target flag, the Windows linker driver, and which
	// system-library search path to use.
	targetOS, targetArch := resolveTarget(opts.Target)

	// Determine output binary name
	if outBin == "" {
		outBin = base
		if targetOS == "wasi" {
			outBin += ".wasm"
		} else if opts.Shared {
			switch targetOS {
			case "darwin", "ios":
				outBin += ".dylib"
			case "windows":
				outBin += ".dll"
			default:
				outBin += ".so"
			}
		} else if targetOS == "windows" {
			outBin += ".exe"
		}
	}

	// v0.14.0: if outBin ends with .o, output the object file directly and skip link
	if strings.HasSuffix(outBin, ".o") {
		data, err := os.ReadFile(objFile)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(outBin, data, 0644); err != nil {
			return nil, err
		}
		return &CompileResult{
			BinFile: outBin,
			IRFile:  irFile,
			ObjFile: objFile,
		}, nil
	}

	// v0.14.0: if outBin ends with .a, package the object into a static archive (.a)
	if strings.HasSuffix(outBin, ".a") {
		arCmd := exec.Command("ar", "rcs", outBin, objFile)
		if out, err := arCmd.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("ar archive failed: %w\n%s", err, out)
		}
		return &CompileResult{
			BinFile: outBin,
			IRFile:  irFile,
			ObjFile: objFile,
		}, nil
	}

	// v0.15: wasm32-unknown-wasi. No host libc and no -lcrypto/-lsqlite3/-lcurl.
	if targetOS == "wasi" {
		return linkWasi(llvmPaths, outBin, objFile, irFile)
	}

	// clang: .o → native binary
	clangArgs := []string{"-o", outBin, objFile}
	// The clang binary that performs the link — llvm-mingw's own when
	// cross-linking Windows, the host LLVM otherwise.
	linkClang := llvmPaths.Clang
	// Cross-compiling: tell clang which platform to emit for.
	if opts.Target != "" && targetOS != "windows" && targetOS != "android" && targetOS != "ios" {
		triple, _ := tripleFor(targetOS, targetArch)
		clangArgs = append(clangArgs, "--target="+triple)
	}
	if targetOS == "android" {
		probe := ProbeAndroidNdk()
		if probe.Found == nil {
			return nil, probe.MissError()
		}
		ndk := probe.Found
		linkClang = ndk.Clang
		triple, _ := tripleFor(targetOS, targetArch)
		clangArgs = append(clangArgs,
			"--target="+triple,
			"--sysroot="+ndk.Sysroot,
		)
	}
	if targetOS == "ios" {
		if runtime.GOOS != "darwin" {
			return nil, IosHostError()
		}
		triple, _ := tripleFor(targetOS, targetArch)
		sdk := "iphoneos"
		if strings.Contains(triple, "simulator") {
			sdk = "iphonesimulator"
		}
		clangArgs = append(clangArgs, "-arch", "arm64", "--target="+triple)
		if out, err := exec.Command("xcrun", "--sdk", sdk, "--show-sdk-path").Output(); err == nil {
			sdkPath := strings.TrimSpace(string(out))
			if sdkPath != "" {
				clangArgs = append(clangArgs, "-isysroot", sdkPath)
			}
		}
	}
	if targetOS == "windows" {
		sysroot := FindMingwSysroot()
		if sysroot == "" {
			return nil, fmt.Errorf("windows cross-link needs llvm-mingw (no sysroot found): install a toolchain from https://github.com/mstorsjo/llvm-mingw/releases (macos-universal / linux variants), unpack it, and point KYLIX_MINGW_ROOT at the unpacked directory (it must contain x86_64-w64-mingw32/lib), or unpack it next to the kylix binary as llvm-mingw/")
		}
		// Prefer llvm-mingw's own clang: it is configured for mingw (CRT
		// defaults, its own ld.lld). A host clang also works given --sysroot,
		// but -fuse-ld=lld searches PATH for the linker and a homebrew-only
		// install usually fails there ("invalid linker name").
		if _, err := os.Stat(filepath.Join(sysroot, "bin", "clang")); err == nil {
			linkClang = filepath.Join(sysroot, "bin", "clang")
		}
		if _, err := os.Stat(filepath.Join(sysroot, "bin", "clang")); err == nil {
			linkClang = filepath.Join(sysroot, "bin", "clang")
		}
		// --ld-path beats -fuse-ld=lld (name lookup): pass the linker binary
		// explicitly so PATH contents can't break the link.
		for _, cand := range []string{
			filepath.Join(sysroot, "bin", "ld.lld"),
			filepath.Join(filepath.Dir(llvmPaths.Clang), "ld.lld"),
		} {
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
				clangArgs = append(clangArgs, "--ld-path="+cand)
				break
			}
		}
		clangArgs = append(clangArgs,
			"--target=x86_64-w64-mingw32",
			"--sysroot="+filepath.Join(sysroot, "x86_64-w64-mingw32"),
		)
	}
	// Shared library vs executable link flags
	if opts.Shared {
		if targetOS == "darwin" || targetOS == "ios" {
			clangArgs = append(clangArgs, "-dynamiclib")
			if opts.DarwinInstallName != "" {
				clangArgs = append(clangArgs, "-install_name", opts.DarwinInstallName)
			}
		} else {
			clangArgs = append(clangArgs, "-shared")
			if targetOS == "android" {
				// Consumers linking by absolute path must not record a build directory.
				clangArgs = append(clangArgs, "-Xlinker", "-soname", "-Xlinker", filepath.Base(outBin))
			}
		}
	} else if targetOS == "linux" {
		// Linux executable: link non-PIE to allow 32-bit absolute relocations. v0.6.2.
		clangArgs = append(clangArgs, "-no-pie")
	}

	// Link system libraries by scanning the IR for stdlib module symbols.
	// v0.6.2: the -L/rpath handling is macOS-only (Homebrew); Linux uses the
	// system default path. v0.7.1 P2: crypto/db/http libraries are unix desktop
	// only (OpenSSL/sqlite3/curl don't exist in the mingw sysroot).
	// v0.15: android and ios do not link -lcrypto/-lpq/-lcurl. iOS sqlite is
	// the system libsqlite3.tbd. Android sqlite is the bundled amalgamation.
	// SHA-256/MD5 on those targets come from portable/hash.c.
	plan, err := planStdlibLibs(targetOS, ir)
	if err != nil {
		return nil, err
	}
	for _, lib := range plan.Libs {
		clangArgs = append(clangArgs, lib)
		if targetOS == "darwin" {
			switch lib {
			case "-lcrypto":
				// OpenSSL 3 may be keg-only, with no unversioned opt/openssl.
				appendHomebrewLib(&clangArgs, "openssl@3")
				appendHomebrewLib(&clangArgs, "openssl")
			case "-lpq":
				appendHomebrewLib(&clangArgs, "libpq")
			case "-lsqlite3":
				appendHomebrewLib(&clangArgs, "sqlite")
			case "-lcurl":
				appendHomebrewLib(&clangArgs, "curl")
			}
		}
	}
	if plan.PortableHash {
		obj, dir, err := compilePortableHash(linkClang, clangArgs)
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(dir)
		clangArgs = append(clangArgs, obj)
	}
	if plan.SqliteAmalgamation {
		obj, dir, err := compileSqliteAmalgamation(linkClang, clangArgs)
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(dir)
		clangArgs = append(clangArgs, obj)
	}
	// v0.7.1 P1: net's Winsock primitives (socket/connect/... declared from
	// ws2_32) — Windows only; unix BSD sockets live in libc.
	if targetOS == "windows" && strings.Contains(ir, "@__kylix_net_socket") {
		clangArgs = append(clangArgs, "-lws2_32")
	}
	// Linux: glibc's libm is a separate DSO — any IR that lowers to math
	// library calls (pow/floor/fmod via llvm intrinsics, FloatToStr %.Ng
	// probing, crypto helpers) fails at link with "DSO missing from command
	// line". libm is harmless when unused; always link it on Linux. v0.7.0
	// (surfaced by the ubuntu-24.04 CI runner's stricter default linker).
	if targetOS == "linux" {
		clangArgs = append(clangArgs, "-lm")
	}
	// v0.10.0 (--gc=boehm): link the Boehm conservative GC. User-data
	// allocations route through GC_malloc, so the library is needed whenever
	// the mode is on. Windows is rejected earlier (llvm-mingw has no libgc).
	// macOS: Homebrew formula is "bdw-gc" (installs to /opt/homebrew/opt/bdw-gc).
	if opts.GC == "boehm" {
		if targetOS == "windows" {
			return nil, fmt.Errorf("--gc=boehm is not supported for the windows target yet (llvm-mingw has no libgc); build without --gc or target unix")
		}
		clangArgs = append(clangArgs, "-lgc")
		if targetOS == "darwin" {
			appendHomebrewLib(&clangArgs, "bdw-gc")
		}
	}
	// Build the link command only after ALL args are collected — exec.Command
	// captures the args slice, and the library-scan section above appends to
	// it after the target branches (a cmd built there would miss the -l libs).
	clangCmd := exec.Command(linkClang, clangArgs...)
	if out, err := clangCmd.CombinedOutput(); err != nil {
		// v0.6.2: cross-compiling on a host that lacks the target's CRT/libc
		// (e.g. linking linux/amd64 from macOS) fails at link even though llc
		// produced a correct object file. Explain instead of a bare clang error.
		if opts.Target != "" && targetOS != runtime.GOOS {
			return nil, fmt.Errorf("clang link failed for target %s (%s produced; linking %s needs that platform's CRT/libc — build on %s or use CI): %w\n%s",
				opts.Target, objFile, opts.Target, targetOS, err, out)
		}
		// Retry with -v so the underlying linker error surfaces in the report
		// (clang otherwise reports only "linker command failed").
		if vout, verr := exec.Command(linkClang, append(clangArgs, "-v")...).CombinedOutput(); verr != nil {
			out = vout
		}
		return nil, fmt.Errorf("clang link failed: %w\n%s", err, out)
	}

	return &CompileResult{
		IRFile:  irFile,
		ObjFile: objFile,
		BinFile: outBin,
	}, nil
}
