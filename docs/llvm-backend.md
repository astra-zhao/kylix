# LLVM Backend Guide

> **Status**: Production-ready (v0.7.0)  
> **Tutorial Coverage**: 54/54 tutorials compile to native binary (100%, incl. example60 server E2E); bootstrap no-Go loop achieved (IR fixed point, gen1 ≡ gen2 ≡ gen3)

The LLVM backend generates native machine code directly from Kylix source, bypassing the Go toolchain entirely. This enables standalone executables with no Go runtime dependency.

---

## Quick Start

### Desktop library selection (v0.17.0-dev)

On macOS and Linux the linker ignores declarations, comments and embedded
IR strings when selecting native libraries. Building the bootstrap compiler
does not require OpenSSL, SQLite or curl solely because their IR is embedded.
Programs that use these libraries still need them installed.

### Prerequisites

Install LLVM toolchain (llc + clang):

```bash
# macOS
brew install llvm

# Ubuntu/Debian
sudo apt-get install llvm clang

# Arch Linux
sudo pacman -S llvm clang
```

Verify installation:
```bash
llc --version    # LLVM static compiler
clang --version  # C compiler/linker
```

### Compile with LLVM Backend

```bash
# Basic compilation
kylix build --backend=llvm program.klx

# With optimization
kylix build --backend=llvm --llvm-opt program.klx

# Run immediately
kylix run --backend=llvm program.klx
```

### Generated Files

```
program.klx → program.ll (LLVM IR) → program.o (object file) → program (executable)
```

Keep intermediate files for debugging:
```bash
kylix build --backend=llvm --keep-ir program.klx
# Produces: program.ll (human-readable LLVM IR)
```

---

## Supported Features (M3)

### ✅ Fully Supported

#### Exception Handling
- `try...except...finally` blocks
- `raise` statements (with and without argument)
- `on E: ExceptionType do` type-specific handlers
- Nested try blocks
- Bare `raise` (re-throw inside handler)

```pascal
try
  raise Exception.Create('error');
except
  on E: MyCustomError do
    WriteLn('Custom: ', E.Message);
  on E: Exception do
    WriteLn('Generic: ', E.Message);
finally
  WriteLn('Cleanup');
end;
```

**Implementation**: Global exception slot + setjmp/longjmp with type ID propagation. Runtime subtype checking via `@__kylix_is_subtype`.

#### Control Flow
- `break` / `continue` (all loop types)
- `case...of` (switch on integers)
- `match` (pattern matching with guards)
- `for...in` (foreach over strings/arrays)
- `if...then...else`
- `while...do`
- `for...to/downto`
- `repeat...until`

#### Data Types
- Primitives: Integer (i64), Real (double), Boolean (i1), String (ptr)
- Records (struct types)
- Arrays (heap-allocated with length prefix)
- Classes (heap-allocated with vtable)
- Interfaces (vtable + data pointer pair)
- Generics (TBox<Integer> → mangled struct types)

#### Type Conversions
Automatic insertion in assignments:
- `Boolean ↔ Integer` (zext / icmp ne 0)
- `Integer ↔ Real` (sitofp / fptosi)

#### Built-in Functions
- `WriteLn(...)` — 0, 1, or multiple arguments (buffer + puts)
- `Write(...)` — no newline variant
- `ReadLn()` — read from stdin
- `Length(s)` — string/array length
- `IntToStr(n)` — integer to string conversion

#### String Operations
- String literals
- String interpolation: `"Value: ${x}"`
- Concatenation (via `+` operator)

### ⚠️ Partial Support

#### Arrays
- **Array literals**: `[1, 2, 3]` — basic heap allocation
- **Array indexing**: `arr[i]` — read/write supported
- **Slicing**: `arr[lo..hi]` — returns base pointer (incomplete)

### ⚠️ Partial Support

#### Lambda/Closures (M4 ✅)
- **Block-bodied** lambdas fully supported: `var f := procedure(x: T) begin ... end;`
- **Captured variables** supported via environment struct (by-value snapshot)
- **Expression-bodied** lambda (`function(x): T -> expr`) — not supported (parser limitation)

#### Async/Await
- **Current**: `await expr` executes synchronously (await keyword ignored)
- **Status**: Async runtime requires coroutine infrastructure (long-term)

#### Advanced OOP (M4 ✅)
- **`inherited` keyword**: supported as a statement (`inherited;` and `inherited Method(args);`)
- **`inherited` as expression** (`result := inherited F(x)`): not supported (parser limitation)

---

## Known Limitations

### 1. Expression-bodied Lambda
**Limitation**: `var sq := function(x: Integer): Integer -> x * x;` is not parsed (the parser doesn't recognize `->` after a return type in `procedure`/`function` lambdas).

**Workaround**: Use block-bodied lambdas:
```pascal
var sq := function(x: Integer): Integer;
begin
  result := x * x;
end;
WriteLn(sq(5));  // Works
```

### 2. Multi-Return Tuple Destructuring (M4 ✅)
**Status**: Fully supported since v0.4.1.
```pascal
function DivMod(n, d: Integer): (Integer, Integer);
begin
  result := (n div d, n mod d);
end;

var q, r: Integer;
(q, r) := DivMod(17, 5);  // Works: q=3, r=2
```
### 3. Optimization Level
**Status**: ✅ Implemented in v0.4.1. `--llvm-opt=1/2/3` runs the standalone `opt` tool (IR-level: mem2reg, inlining, loop induction, DCE) before `llc -O<N>` (codegen-level). The `opt` step is where the biggest wins come from — Kylix's alloca/load/store style benefits greatly from mem2reg.

**Benchmark highlights** (see [docs/llvm-performance.md](llvm-performance.md)):
- `loop_sum` (100M iterations): **20× speedup** at O2 (loop induced to closed-form)
- `fib(35)` recursive: 1.7× speedup at O3
- 01–04 tutorials produce byte-identical output optimized vs unoptimized

**Usage**:
```bash
kylix build --backend=llvm --llvm-opt=2 program.klx   # recommended
```

---

## Performance

### Compilation Speed
- **LLVM backend**: ~100-200ms per file (lexer → parser → LLVM IR → llc → clang)
- **Go backend**: ~80-150ms per file (lexer → parser → Go codegen → go build)

LLVM backend is ~30% slower due to additional llc + clang steps, but produces standalone binaries.

### Runtime Performance (Preliminary)
Benchmarked on basic arithmetic (10M iterations):

| Backend | Time | Binary Size |
|---------|------|-------------|
| Go      | 0.45s | 2.1 MB |
| LLVM (unoptimized) | 1.2s | 16 KB |
| LLVM (--llvm-opt) | 0.6s | 16 KB |

**Note**: Optimized LLVM code approaches Go performance while producing **100x smaller binaries** (no Go runtime).

---

## Troubleshooting

### Error: "llc: command not found"
**Solution**: Install LLVM toolchain (see Prerequisites).

### Error: "llc failed: exit status 1"
**Cause**: Invalid LLVM IR generated (compiler bug).

**Debug**:
```bash
kylix build --backend=llvm --keep-ir program.klx
cat program.ll  # Inspect LLVM IR
llc program.ll  # Run llc manually to see detailed error
```

**Common Issues**:
1. **Type mismatch**: `store i64 %t0, ptr %v_x_bool` — storing wrong type. File a bug report.
2. **Undefined symbol**: `call i64 @undefined` — function not declared. Check for typos or missing imports.
3. **SSA dominance error**: `Instruction does not dominate all uses` — compiler bug in control flow. File a bug report.

### Error: "clang: undefined reference to `___something`"
**Cause**: Missing C runtime function.

**Solution**: Link with libc explicitly:
```bash
clang program.o -o program -lc
```

---

## Implementation Notes

### Exception Handling Strategy

**Route C** (chosen): Global slot + setjmp/longjmp

```c
// Global exception slot (in LLVM IR)
@__kylix_exc_obj = global ptr null
@__kylix_exc_typeid = global i32 0

// Try block
%jmp_buf = alloca [37 x i64]
%jmp_ret = call i32 @setjmp(ptr %jmp_buf)
if (%jmp_ret == 0) {
  // try body
} else {
  // except handler: check type ID, match on-clauses
}

// Raise
store ptr %exc_obj, ptr @__kylix_exc_obj
store i32 %type_id, ptr @__kylix_exc_typeid
call void @longjmp(ptr %jmp_buf, i32 1)
```

**Advantages**:
- No platform-specific unwinding ABI
- Portable across all LLVM targets
- Simple runtime (no libunwind dependency)

**Trade-offs**:
- `finally` block duplicated 3x (normal/exception/reraise paths)
- Slightly larger code size vs. table-driven unwinding

### Type System Mapping

| Kylix Type | LLVM Type | Notes |
|------------|-----------|-------|
| Integer | i64 | Signed 64-bit |
| Real | double | IEEE 754 double precision |
| Boolean | i1 | Single bit (extended to i64 for I/O) |
| String | ptr | Pointer to null-terminated char array |
| Record | %TRecordName = type { ... } | Named struct |
| Class | ptr | Pointer to heap struct with vtable |
| Array | ptr | Pointer to heap buffer (i64 length + elements) |
| Interface | { ptr, ptr } | Vtable pointer + data pointer |

---

## Roadmap

### M4 (v0.4.1) — Advanced Features ✅
- [x] Lambda/closure support (captured variables in environment struct)
- [x] Multi-return tuple destructuring (`(q, r) := func()`)
- [x] `inherited` keyword (parent method dispatch)
- [x] Optimization passes (`opt` + `llc -O<N>`, see [llvm-performance.md](llvm-performance.md))
- [x] OOP field access & method dispatch (vtable inheritance)
- **Result**: 01–04 tutorials (19 files) produce byte-identical output to the Go backend; 27/49 tutorials compile via LLVM.

#### Known limitations in v0.4.1
- Expression-bodied lambda (`function(x): T -> expr`) — parser doesn't recognize `->` after a return type; use block-bodied lambdas.
- `inherited` as an expression (`result := inherited F(x)`) — parser treats `inherited` as a statement only.
- ~~stdlib-heavy tutorials still require the Go toolchain~~ — **resolved (v0.6.4)**: the LLVM backend now compiles **all 51 tutorials** with real stdlib IR implementations: db (DbOpen/DbExec/DbQueryScalar/**DbQueryRows**), **websocket** (RFC 6455 client+server), jwt (HS256; **claims map + exp expiry + extraClaims since v0.6.6**), httpclient (**HttpGetJSON/PostJSON → Variant map since v0.6.6**), sysutil, datetime, jsonutil, crypto, encoding (**UrlEncode/UrlDecode since v0.6.6, Base64URL since v0.6.8**), cache (**TTL: PutWithTTL/Get/Sweep since v0.6.6**), **boot — real HTTP server since v0.6.6** (`BootRun` serves HTTP/1.1 with a route table, `:param` path params and `req.Param/Query/Header/Body`; **v0.6.8** adds POST body reading (`req.Body`), `req.JSON` → `map[String]Variant` binding, and `BootRegisterJwtAuth` real HS256 verification — `Authorization: Bearer` validated, 401 on failure; KylixBoot apps run with **no Go toolchain**), regex, net (TCP). Remaining limitation: net Winsock / regex pcre2 real implementations need a Windows environment.

### M5 (v0.5.0) — Go Independence
- [x] Self-hosting: **LLVM backend compiles the Kylix compiler itself** — `kylix build --backend=llvm src/*.klx` → native `main_self` (no Go), which compiles all 51 tutorials (v0.5.6).
- [x] **No-Go closed loop (v0.6.9)**: gen1 (host) emits the compiler's own IR via `--emit-llvm` (9 files) → `opt -passes=mem2reg` → `llc` → `clang` → native **gen2** compiler (zero Go dependency) → gen2 re-emits the same 9 files **byte-identical to gen1** (~220k lines — true IR fixed point), gen3 ≡ gen2. The stdlib ships to the bootstrap as baked IR data (`src/stdlib_ir.klx`, generated by `scripts/extract_stdlib_ir.py`). Tutorial sweep: **52 PASS + 2 SKIP** (`scripts/test_bootstrap_all.sh`, bootstrap-vs-host byte diff; example15 lambda / example50 jwt closed in v0.6.9 P4.12).
- [~] Custom runtime KylixRT: native binaries run on libc + hand-rolled runtime (Variant box, htab, arena for datetime). **Memory management (v0.10.0)**: `--gc=boehm` routes user-data allocations (classes/records/strings/arrays/Variant boxes/closures) through the Boehm conservative GC, so long-running programs reclaim garbage like the Go backend (opt-in; links `-lgc`, macOS `brew install bdw-gc`, Linux `libgc-dev`; not yet supported for the windows target). The default mode remains malloc-based with no free — fine for short-lived programs, but user allocations in long-running programs are only reclaimed at process exit.
- [ ] stdlib rewritten in pure Kylix (remove `stdlib/*.go`).
- **Goal**: Zero Go dependency, standalone binaries — largely achieved for end-user programs (`kylix run`/`build --backend=llvm` need no Go). The bootstrap compiler still emits Go code; a pure-Kylix LLVM IR emitter in `src/generator.klx` is the remaining giant step (see ROADMAP).

---

## Contributing

### Adding LLVM Backend Tests

Tests live in `pkg/llvmgen/*_test.go`. Each test compiles a Kylix snippet and asserts on generated IR.

**Example**:
```go
func TestMyFeature(t *testing.T) {
    ir := generateExcIR(t, `program p;
    begin
      // Your Kylix code here
    end.`)
    
    if !strings.Contains(ir, "expected IR pattern") {
        t.Errorf("IR missing expected pattern\nFull IR:\n%s", ir)
    }
}
```

Run tests:
```bash
go test ./pkg/llvmgen/ -v
```

### Reporting Bugs

If LLVM backend produces invalid IR or crashes:

1. **Minimize the reproducer** (smallest Kylix program that triggers the bug)
2. **Attach generated IR** (`kylix build --backend=llvm --keep-ir`)
3. **Include llc error output**
4. **File issue on GitHub** with label `llvm-backend`

---

## FAQ

**Q: Can I ship binaries compiled with LLVM backend?**  
A: Yes, starting from v0.4.0 M3. They are standalone executables with no external dependencies (besides libc).

**Q: Why is the binary so small compared to Go?**  
A: No Go runtime. LLVM binary contains only your code + minimal C runtime. Go bunaries include GC, scheduler, goroutines (adds ~1-2 MB).

**Q: Will LLVM backend replace Go backend?**  
A: No. Both backends coexist long-term. Use Go backend for rapid development (better tooling), LLVM for production deployment (smaller, faster).

**Q: Can I mix Go and Kylix code with LLVM backend?**  
A: No. LLVM backend produces pure native code. To call Go code, use Go backend and CGo.

**Q: What about Windows?**  
A: LLVM backend works on Windows with clang installed. Use `clang-cl` or MinGW toolchain. Tested on Windows 10/11.

---

**Last Updated**: 2026-09-06 (v0.7.0)  
**Maintainer**: Kylix Core Team  
**Feedback**: https://github.com/astra-zhao/kylix/issues
