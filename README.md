# Kylix - Modern Pascal Language

[![Official Site](https://img.shields.io/badge/official-kylix.top-4f6ef7.svg)](https://kylix.top)
[![中文文档](https://img.shields.io/badge/lang-中文-red.svg)](README_CN.md)
[![Version](https://img.shields.io/badge/version-0.19.0-blue.svg)](CHANGELOG.md)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](#license)
[![Self-Hosting](https://img.shields.io/badge/self--hosting-100%25-brightgreen.svg)](ROADMAP.md)

Kylix is a modern reimagining of Pascal, designed to compile to Go or to native binaries via the LLVM backend. It combines the clarity and simplicity of Pascal with modern language features, and ships with a full IDE toolchain and editor integrations.

> 🌐 **Official Website**: [https://kylix.top](https://kylix.top) — interactive docs, live examples, and the full feature showcase.
>
> **[v0.19.0](docs/v0.19.0.md)** reduces allocations in the lexer, fixed regex checks and JSON reads, and aligns JSON array access on Go and LLVM. [Download v0.19.0](https://github.com/astra-zhao/kylix/releases/tag/v0.19.0).
>
> **[v0.18.0](docs/v0.18.0.md)** adds standalone mobile libraries, context-aware completion and source breakpoints. [Download v0.18.0](https://github.com/astra-zhao/kylix/releases/tag/v0.18.0).
>
> **[v0.17.0](docs/v0.17.0.md)** fixes adjacent comments, incomplete input diagnostics, standard library lookup, bootstrap exit codes and desktop LLVM library selection.

> 🚀 **v0.16.0**: **`kylix mobile` for the flashcard example.** `doctor`, `check`, `serve`, and `build android amd64|arm64` / `build ios simulator|device` wrap `apps/vocab`. A wrong `ANDROID_NDK_HOME` does not fall through to `ANDROID_NDK_ROOT`. On a non-macOS host, iOS targets fail before a `.a` is written and name macOS, a full Xcode, and `xcodegen`. CI runs doctor/check/both Android ABIs and the iOS refusal on `mobile-android`, a vocab simulator `.a` on `mobile-ios`, and the WSL line on `llvm-windows`. Beginner steps: [docs/MOBILE_TUTORIAL_CN.md](docs/MOBILE_TUTORIAL_CN.md). Command reference: [docs/MOBILE_COMMANDS.md](docs/MOBILE_COMMANDS.md). Simulator taps stay manual. AES/PBKDF2, httpclient, and libpq stay rejected on android/ios. See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.15.0**: **Sample shells, wasm32-wasi, and a mobile stdlib.** Android (Kotlin + JNI + OkHttp) and iOS (SwiftUI + URLSession) share `apps/shared/mobilecore.klx` (validation + JSON contract, no HTTP). KylixAdmin adds `POST /api/login`, `POST /api/refresh`, `POST /api/logout`, and `GET /api/notes`. One user can hold several refresh tokens (one row per `jti`, cap 8). Shells persist the session in EncryptedSharedPreferences / Keychain. CI checks Android ELF `.so` files on Linux and iOS `.a` symbols plus an SDK link smoke on macOS; it does not boot a simulator ([mobile guide](docs/MOBILE_APPS.md)). LLVM target `wasi/wasm32` is `wasm32-unknown-wasi` (no DOM); `--wasm` stays `GOOS=js` ([WASI guide](docs/WASI.md)). On android/ios, SHA-256/MD5 use a portable hash, sqlite is per-target, and libcurl/OpenSSL/libpq are not linked. AES/PBKDF2 and httpclient stay unavailable there. See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.14.0**: **Compiler Multiplatform Capabilities — C ABI Export & Mobile Cross-Compilation.** Export functions/procedures with **`[Export]` / `[Export('c_symbol')]`** as standard C ABI symbols; compiler-injected **`kylix_free`** establishes strict cross-boundary memory ownership. **`--shared`** produces shared libraries (`.so`/`.dylib`/`.dll`) with `@main` promoted to `@llvm.global_ctors` module constructors; direct `.o` object and `.a` static archive outputs supported. Expanded **Target Triples** for Android (`android/arm64`, `android/amd64`) and iOS (`ios/arm64`, `ios/simulator-arm64`); `FindAndroidNdk()` auto-discovery; native `platform IOS minos 16.0` dynamic & static libraries linked via Xcode; C host `dlopen`/`dlsym` E2E 100% verified. See [CHANGELOG.md](CHANGELOG.md) & [C ABI Guide](docs/EXPORT_C_ABI.md).
>
> 🚀 **v0.13.0**: **KylixAdmin becomes a PWA — and gets login rate limiting.** The console is now installable from a mobile browser (manifest + service worker + icons, all baked into the single binary via `[Embed]`); static assets are cached offline while pages stay network-only. The `≤900px` breakpoint got mobile-first enhancements (list tables become stacked cards labelled by `data-f`, 44px touch targets, forms full-width). Login rate limiting (20 failures / 15 min / IP → 429) reads `login_logs` rather than an in-memory bucket, so both backends and restarts see the same window. See [CHANGELOG.md](CHANGELOG.md) and the [H5 guide](docs/H5_GUIDE.md).
>
> 🚀 **v0.12.0**: **KylixAdmin goes portable — and deployable as one file.** The admin console now runs on **sqlite or postgres with the same Kylix source**: a pure-Kylix dialect layer, a **libpq backend on the LLVM side** (native code, no Go at runtime), and a dual-backend E2E that proves it — 23 scenarios run as sqlite×{Go,LLVM} and postgres×{Go,LLVM} with **byte-identical transcripts**. Tables are now generated from `[Entity]` metadata (create when missing, `ALTER TABLE ADD COLUMN` when the metadata grows, type drift only warned about), and a new **`[Embed('views','static')]`** file-level attribute bakes templates and assets into the binary — so **one executable is the whole console** ([deployment guide](docs/ADMIN_DEPLOY.md)). See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.11.0**: **KylixAdmin gets productive.** The **generic CRUD engine** — annotate a class and get list/search/sort/pagination, create/edit forms with validation, delete, audit logging, a sidebar entry and permission points, with no new handler, template or SQL ([guide](docs/ADMIN_CRUD_GUIDE.md)). The metadata comes from the compiler on **both** backends: a new `entitymeta` stdlib module (the LLVM backend had no ORM/validation annotation support at all), new annotations `[Label]/[Searchable]/[Hidden]/[Nullable]/[Default]/[ReadOnly]`, and emission gated on the program actually declaring an `[Entity]` class (entity-free IR stays byte-identical). Every table migrated — `main.klx` went from 775 to 103 lines. Plus a **dashboard** (stat cards + a dependency-free integer-geometry SVG chart), a **personal centre** (password change, avatar), and a **UI design system** (design tokens, components, three-state light/dark theme rendered server-side, responsive). Also fixed on the way: the LLVM cookie parser never skipped the space after `;` (every cookie but the first was invisible), and `DbQueryScalar` crashed on a NULL column. Dual-backend E2E is now **22 scenarios** diffed byte-for-byte. See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.10.0**: **KylixAdmin begins.** **Boehm GC for the LLVM backend** (`--gc=boehm` opt-in: ~110 user-data allocation sites route to `GC_malloc`; default malloc-mode IR byte-identical; maxRSS 62MB→22MB on the GC tutorial) closes issue #1 — memory semantics now align with the Go backend. Plus **KylixAdmin P2**: authentication & RBAC for the pure-Kylix admin app (`apps/admin/`) — PBKDF2-HMAC-SHA256 (`Pbkdf2Hash/Pbkdf2Compare`, replacing the cross-backend-incompatible BCrypt), `SessionRegenerate` (fixation defense), session-first `[Authenticated]`, a **real `[Role]` guard** (the LLVM side was an empty stub), persistent failure lockout, Remember-me, users/roles/logs pages (4 controllers, 15 routes), and a **dual-backend E2E** (`apps/admin/e2e.sh`, 12 curl scenarios diffed byte-for-byte between the Go and LLVM forms, now a CI job). Also: a mixed-allocator GC bug fix (htab nodes were malloc'd while keys/values were GC'd — live map/session data could be wrongly collected). See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.9.0**: **1.0.0-rc polish.** KylixBoot framework completion (Session + CSRF, multipart file upload, `TResponse.Download/FileBytes/CSV`, pagination, template layout/partials — three backends from one source), the **bootstrap boot server is live** (example60's SKIP is lifted: the no-Go compiler now compiles and serves a real HTTP app), stdlib IR rebake pipeline closed-loop (`scripts/rebake_stdlib_ir.sh` with an `opt -passes=verify` gate, 139→179 signatures), and **CI is green on all three platforms again** (10 jobs, first time since 2026-08-13) plus a perf-regression gate and an API-stability freeze promise ([docs/API_STABILITY.md](docs/API_STABILITY.md)). IR fixed point holds (gen1 ≡ gen2, 267k lines byte-identical). See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.8.0**: **Self-hosted stdlib (truly self-contained).** `stdlib/stringutil.klx` (~490 lines, 20 functions — Trim/Split/Join/Pad…) compiled from one source to all three backends, per-request arena promotion (long-running servers don't leak), htab magic-check hardening on both ends (corrupt-handle bugs now abort with exit 217 instead of delaying into heap corruption), boot-server multi-cookie + realloc'd response assembly. See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.7.2**: **CI all green + stability debt.** The selfrepro job verifies the real `--emit-llvm` IR chain (gen1 → gen2 → byte-compare), the LLVM backend supports class-method multi-returns via vtable slots, and the Boot* function table got a single source of truth (`internal/bootapi`). The retired Go-codegen bootstrap path now errors explicitly.
>
> 🚀 **v0.7.1**: **Windows as a first-class citizen** — a pure-Kylix regex engine (backtracking VM, three-backend parity), real Winsock networking (`-lws2_32` auto-link), and `--target windows` cross-linking via llvm-mingw (`--ld-path` + `--sysroot`).
>
> 🚀 **v0.7.0**: **Web page development + web framework.** A pure-Kylix Mustache-style template engine (`stdlib/template_engine.klx`, three backends from one source), page-render APIs (`res.HTML`/`Redirect`, `req.Form`/`Cookie`, custom 404/500 error pages, `static/` assets, real `BootRun` HTTP server on both Go and LLVM backends), a first-class `error` type, and the **example60 web-framework tutorial runs as a real end-to-end HTTP server test** (launch + curl + kill). The bootstrap no-Go loop from v0.6.9 (byte-identical IR fixed point, gen1 ≡ gen2 ≡ gen3) remains intact. See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.6.9**: **The bootstrap compiler fully escapes Go.** The compiler's own source (`src/*.klx`, 9 files) emits LLVM IR via `--emit-llvm` and links into a zero-Go-dependency native `gen2` compiler, with **gen1 ≡ gen2 ≡ gen3 byte-identical (~220k lines — a true IR fixed point)**. The stdlib enters the bootstrap as baked IR data (`src/stdlib_ir.klx`), avoiding a hand-written 15.5k-line Go port. Tutorial sweep: **51/51 PASS** (bootstrap-vs-host byte diff, after the P4.12 lambda/JwtSign fixes). See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.6.8**: boot server enhancements + stdlib completion + JetBrains plugin polish. `BootRun` reads POST bodies (`req.Body()`), `req.JSON()` binds JSON to a `map[String]Variant`, `BootRegisterJwtAuth` really validates `Authorization: Bearer` (HS256); stdlib adds `Base64URLEncode/Decode` + nested-object JSON; the JetBrains plugin gains a `.klx` file icon, a Kylix run configuration (`kylix run`), and undefined-identifier warnings. See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.6.7**: **JetBrains plugin** — a full Gradle Kotlin project (`jetbrains-plugin/`): TextMate syntax highlighting, LSP4IJ bridge to `kylix lsp` (completion/navigation/rename/formatting), 25 live templates, plus a complete install & usage manual. ROADMAP #9 ✅. See [CHANGELOG.md](CHANGELOG.md).
> 🚀 **v0.6.6**: KylixBoot HTTP server + stdlib completion. `BootRun` now serves real HTTP/1.1 on the LLVM backend (route table, `:param` path params, `req.Param/Query/Header/Body`) — KylixBoot apps run with **no Go toolchain**. Plus JWT claims (Verify returns a claims map with exp expiry; JwtSubject/GetString/GetInt; Sign extraClaims), cache TTL (PutWithTTL/Sweep), HttpGetJSON → Variant map, UrlEncode/Decode, Variant div/mod. See [CHANGELOG.md](CHANGELOG.md).
> 🚀 **v0.6.5**: WS loopback + hand-rolled SHA-1 fix + KylixRT polish + performance. Single-process WebSocket echo loopback (two-phase `WsDialConnect`/`WsDialFinish` — no threads), hand-rolled SHA-1 replaces OpenSSL, string-interpolation overflow fix, and the LLVM backend got a **30× faster `-O0` build** (11.5 s → 0.38 s on the bootstrap compiler) via single-pass DCE, pre-opt caching, mem2reg and `-disable-verify`. See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.6.4**: LLVM stdlib real implementations — `db.DbQueryRows` (rows as `array of Variant`, each a map via a new Variant map tag + `row['col']` indexing) and the complete **websocket** module (RFC 6455 client + server: WsDial / WsAccept / WsSend / WsRecv / WsClose — handshake, text frames, ping/pong auto-answer). Tutorials **51/51** on both the Go and LLVM backends. See [CHANGELOG.md](CHANGELOG.md).
>
> 🚀 **v0.6.3**: jwt dual-end real implementation (HS256 sign/verify, byte-identical to Python) + Distribution B (bundle the LLVM toolchain) + Variant call-argument segfault fixes.
>
> 🚀 **v0.6.2**: Cross-platform — LLVM target triples parameterized, **Linux 51/51 tutorials**, `kylix doctor` preflight checks.
>
> 🚀 **v0.6.1**: KylixRT — `kylix run` produces and runs a native binary with **no Go toolchain** (auto-detects Go/LLVM).
>
> 🚀 **v0.6.0**: Performance benchmarks + LLVM `-O2` verification (575 ms vs 11.5 s at `-O0`).
>
> 🔥 **v0.5.9** — The host and bootstrap compilers now emit matching base interfaces (`type TNode interface`) for `src/*.klx`. Fixes cover GenerateClassDecl, ClassIsBaseStr in CollectClassTypes and polymorphic type names. KylixBoot routing and injection (`[Controller]`, `[Get]`, `[Inject]`) and ORM generation (`[Entity]`, `[Repository]`, `[Query]`, ToRow/FromRow, FindAll/FindById/Save/DeleteById and query methods) landed in `src/generator.klx`. `self_gen2 ≡ self_gen3` across 7,388 lines. All **51/51** tutorials and 16 test packages passed. See [CHANGELOG.md](CHANGELOG.md).
>
> 🔥 **v0.5.8** — GenerateTypeExpression now uses the Dynamic flag to distinguish fixed arrays `[Size]T` from slices `[]T` in generic classes. This fixes a Push panic caused by an empty Items slice in example21. Self-reproduction remained stable. All 16 test packages and **51/51** tutorials passed. See [CHANGELOG.md](CHANGELOG.md).
>
> 🔥 **v0.5.7**: LLVM backend bootstrap self-host achieves **51/51 (100%)** — the bootstrap source `src/*.klx` (7 files, 5250 lines) compiles via the LLVM backend into a native binary `main_self` (**no Go dependency**), which compiles all 51 tutorial examples producing Go code that `go build` succeeds and **runs correctly**. This release fixes 28 codegen bugs + porting gaps across three categories: (1) LLVM codegen bugs (Exit/funcExit behind the v0.5.5 integer parsing failure, bare method calls, string concat overflow, null guards, htab_get, map undef, repeat NextToken, Exception order); (2) Porting gaps (record/enum value types, stdlib function dispatch + error wrapping, KylixBoot types, lambda, string escaping, multi-return, generics TStack<Integer>, validation stub, unit interface/implementation); (3) Debugging techniques (lldb by function name, main.ll IR, in-repo sweep, no-underscore filenames, multi-file unit build, generic `>` not consumed). go test 16 packages green, tutorials **51/51 (100%)**. See [CHANGELOG.md](CHANGELOG.md).
>
> 🔥 **v0.5.4**: LLVM backend self-hosting compiles — the bootstrap source `src/*.klx` (7 files, 5250 lines) now compiles via the LLVM backend into a native binary `kylix_self_llvm` (127KB, **no Go dependency**), advancing the KylixRT milestone ("LLVM backend can compile the Kylix compiler itself"). IR generation succeeds (736KB) → llc passes → links to native binary → runs exit 0 producing Go code (with real newlines + WriteLn statement recognition + is/as runtime type dispatch). This release fixes 20+ LLVM backend gaps (type system, global variables, record support, external methods, is/as runtime RTTI, map value typing, builtins). go test 16 packages green, tutorials **51/51 (100%)**. See [CHANGELOG.md](CHANGELOG.md).
>
> 🔥 **v0.5.3**: Self-hosting compiler completes the round-trip and self-reproduces — the bootstrap-generated compiler `kylix_self2` correctly compiles programs (hello.klx → `Hello, World!`), AND `kylix_self2` recompiles `src/*.klx` into `kylix_self3` (a working compiler that compiles hello). The compiler can compile itself. Three fixes in `src/generator.klx` (host `generator/` untouched): `Args` builtin, conditional imports (self-detection guard via split scan needles), and `WriteEscapedGoString` `\n`/`\t`/`\r` escape preservation. `self_7.go` ≡ `self_7_gen2.go` (5390 lines, near fixpoint).
>
> 🎉 **v0.5.2**: Self-hosting compiler builds — the bootstrap source `src/*.klx` (7 files, 5250 lines) now compiles into a runnable `kylix_self` binary (208 Go build errors → 0). Opt-in polymorphic base-class → interface codegen (programs using `is`/`as` emit base classes as empty interfaces; others keep struct embedding for field inheritance → no tutorial regression) + `Args` builtin. `kylix_self` runs and emits 5238 lines of Go compiler code. go test 16 packages green, tutorials **51/51 (100%)**.
>
> 🎉 **v0.5.1** — Variant maps now store boxed values, compare by tag and support JsonDecodeMap and unboxing through JsonGet functions. Variant arithmetic dispatches by tag, with string concatenation for `+`, integer results for two integers and doubles otherwise. Assignments such as `n := v` unbox through coerceValue. 274 LLVM tests and **51/51** tutorials passed.

> 🎉 **v0.5.0** — Variant scalars and arrays use boxed `{tag, payload}` pointers. Assignment boxes by type, while comparison and WriteLn dispatch by tag. JsonGetArray now returns tagged Variants with numeric behavior matching Go JSON float64 values. Fixed `Length(arr)` dispatch. 266 LLVM tests and **50/50** tutorials passed.

## Features

### Core Pascal Features
- Strong typing with type inference
- Procedures and functions
- Control structures (if, while, for, case, repeat)
- Records and arrays
- Exception handling

### Modern Additions
- **Type Inference**: `var x := 42;` — infers Integer from literal
- **Generic Constraints**: `TBox<T: IComparable>` — validate type parameters
- **Lambda Expressions**: `var square = (x: Integer) -> x * x;`
- **Generics**: Declare type parameters: `TList<T>`, `function Foo<T>(x: T): T`
- **Generic Type References**: `TList<Integer>`, `TPair<String, Integer>`
- **Async/Await**: `async function FetchData(): String;`
- **Pattern Matching**: `match value { 0 => 'zero', _ => 'other' }`
- **Classes & Interfaces**: Object-oriented programming support
- **Properties**: With getters and setters
- **ForEach Loops**: `for item in collection do`
- **String Interpolation**: `'Hello, ${name}!'`
- **Modern Exception Handling**: try/except/finally, `on E: Type do` clauses

### Complete Toolchain (v0.2.0+)
- **Testing**: `kylix test` — discover and run `Test*` procedures in `*_test.klx` files (`--backend=llvm` runs them without Go)
- **Benchmarking**: `kylix bench` — measure performance of `Bench*` procedures (`--backend=llvm` supported)
- **Documentation**: `kylix doc` — generate Markdown from `//` doc comments
- **Type Checking**: Enhanced with error codes (KLX001–499), recovery, and "did you mean?" suggestions
- **LSP Server**: Full IDE support with completion, hover, diagnostics, signature help and incremental sync (v0.2.3).
- **Package Manager**: `kylix add`, `kylix remove`, `kylix publish` for dependency management
- **REPL** supports multiline input, tab completion, `:load` and `:type` (v0.2.3).
- **Debugger** integrates with Delve via `kylix debug` (v0.2.3).
- **WebAssembly** builds with `kylix build --wasm` (v0.2.3).
- **WASI**: `kylix build --wasi` — compile to WebAssembly System Interface (v0.3.0-alpha)
- **LLVM Backend**: `kylix build --backend=llvm` — native code without Go toolchain. **All 57 tutorials compile and run on the LLVM backend (100%)** — Go backend sweep 58/58 (the multi-file module example counts twice), with per-instruction DWARF debug info (`-g`, LLDB line-stepping + variable inspection, including class methods/lambdas via DISubprogram and block scopes via DILexicalBlock), generic class methods (TStack<T>.Push/Pop), static arrays with real lower bounds, and a growing stdlib with real IR implementations: db (DbOpen/DbExec/DbQueryScalar/**DbQueryRows**), **websocket** (RFC 6455 client+server), jwt (HS256), httpclient, sysutil, datetime, jsonutil, crypto (incl. **PBKDF2**, v0.10.0), encoding, cache, boot, plus pure-Kylix units compiled from one source to all three backends: **regex** (backtracking engine, v0.7.1), **stringutil** (v0.8.0), **template_engine** with layout/partials (v0.9.0). Also: `--target` cross-compilation (v0.6.2), `--llvm-opt=2` optimization channel, **`--gc=boehm`** (v0.10.0, opt-in Boehm GC), `kylix doctor` environment preflight, and **`--emit-llvm`** (v0.6.9) — the bootstrap compiler's own IR output, which is the basis of the no-Go self-hosting loop.
- **Bootstrap, No-Go Loop (v0.6.9)**: the compiler's own source (`src/*.klx`) emits LLVM IR, links into a native `gen2` compiler with zero Go dependency, and iterates to a **byte-identical IR fixed point** (gen1 ≡ gen2, ~267k lines). The stdlib ships to the bootstrap as baked IR data (`src/stdlib_ir.klx`). **Tutorial sweep 57 PASS + 1 SKIP** (bootstrap-vs-host byte-diff, `scripts/test_bootstrap_all.sh`; the skip is example60's launch+curl E2E, itself lifted in v0.9.0 via the bootstrap boot server).
- **KylixBoot Framework**: Spring Boot–style annotation-driven web apps (v0.3.1)
- **Annotation Auto-Wiring**: `[Controller]`/`[Get]`/`[Post]`/`[Put]`/`[Delete]` auto route registration (v0.3.2)
- **Dependency Injection**: `[Service]`/`[Component]`/`[Inject]` compile-time auto-wiring (v0.3.2)
- **Procedure Handlers**: `procedure M(req; res)` alongside function-style handlers (v0.3.2)
- **Validation Annotations**: `[Required]`/`[Email]`/`[Min]`/`[Max]`/`[MinLen]`/`[MaxLen]` → `Validate()`/`IsValid()` (v0.3.2)
- **Security Annotations**: `[Authenticated]`/`[Role('admin')]` per-route guards (v0.3.2)
- **ORM Annotations**: `[Entity]`/`[Column]`/`[PrimaryKey]`/`[Repository]`/`[Query]` declarative data layer (v0.3.2)
- **Annotation Diagnostics**: KLX207–KLX213 framework contract errors (v0.3.2)

- **Localization** supports Chinese diagnostics with `KYLIX_LANG=zh` (v0.2.3).

## Installation

### Option 1: Download a prebuilt binary (GitHub Release)

The v0.19.0 release includes the following files.

| Asset | What it is |
|---|---|
| `kylix-linux-amd64` / `kylix-linux-arm64` / `kylix-darwin-amd64` / `kylix-darwin-arm64` / `kylix-windows-amd64.exe` | the `kylix` CLI (single Go binary — Go backend built in; LLVM backend needs a local toolchain, see below) |
| `kylix-bootstrap-linux-amd64.tar.gz` / `kylix-bootstrap-macos-arm64.tar.gz` | the **bootstrap compiler** `main_self` — Kylix compiled by itself, a pure native binary with **no Go at runtime** + a `USAGE.md` ([docs/BOOTSTRAP_USAGE.md](docs/BOOTSTRAP_USAGE.md)) |
| `kylixadmin-linux-amd64` / `kylixadmin-darwin-arm64` | KylixAdmin server binaries |
| `SHA256SUMS` | SHA-256 checksums for the ten downloads |
| `llvm-mingw-ucrt-x86_64.zip` | Windows-native LLVM toolchain for the LLVM backend on Windows (llc/opt/clang + mingw-w64 sysroot) |

**Linux / macOS** (pick the asset matching your platform):

```bash
gh release download v0.19.0 -R astra-zhao/kylix -p 'kylix-linux-amd64'    # or from the Releases page
mv kylix-linux-amd64 kylix && chmod +x kylix
sudo mv kylix /usr/local/bin/    # or any directory on PATH
kylix doctor                     # verify go / llc / clang / opt / sqlite3 / curl / openssl
```

macOS notes:

- if you downloaded the binary with a **browser** it carries Gatekeeper's
  quarantine flag and will be killed on launch — clear it once:
  `xattr -dr com.apple.quarantine kylix` (curl/`gh` downloads are unaffected)
- the LLVM backend needs `brew install llvm` (ensure `llc`/`clang` are on
  PATH); without a Go toolchain `kylix run` automatically falls back to LLVM

**Windows**:

```bat
ren kylix-windows-amd64.exe kylix.exe
kylix.exe doctor
```

- the Go backend needs a Go toolchain; for the **LLVM backend** download the
  `llvm-mingw-ucrt-x86_64.zip` asset, unpack it, and either put its `bin\`
  directory on `PATH` or place the unpacked toolchain next to `kylix.exe`
  (FindLLVM also looks for `llvm\bin` beside the executable)

**Bootstrap tarball** (optional — no-Go compiler):

```bash
tar xzf kylix-bootstrap-macos-arm64.tar.gz    # main_self + USAGE.md
```

The bootstrap compiler compiles Kylix to LLVM IR (`main_self --emit-llvm
hello.klx`) with no Go toolchain installed; the IR is then lowered with
`llc`/`clang` — the full loop and its runtime library requirements
(`libcrypto`/`libsqlite3`/`libcurl`) are documented in
[docs/BOOTSTRAP_USAGE.md](docs/BOOTSTRAP_USAGE.md).

### Option 2: Build from source

```bash
# Clone the repository
# Requires Go 1.25 or later
git clone https://github.com/astra-zhao/kylix.git
cd kylix

# Build the compiler
go build -o kylix ./cmd/kylix

# Add to PATH (optional)
export PATH="$PWD:$PATH"
```

The **Go backend** (default) needs a Go toolchain. The **LLVM backend**
(`--backend=llvm`) produces native binaries with **no Go runtime dependency**,
but needs the LLVM toolchain — check with `kylix doctor`:

```bash
# macOS
brew install llvm
# Linux
sudo apt-get install llvm clang libsqlite3-dev libcurl4-openssl-dev libssl-dev

./kylix doctor   # diagnoses go / llc / clang / opt / sqlite3 / curl / openssl
```

`kylix run` auto-selects: Go when a Go toolchain is on PATH, otherwise the LLVM
backend — so on a machine with LLVM installed but no Go, `kylix run hello.klx`
still works. Cross-compile with `--target`: `kylix build --backend=llvm --target=linux/amd64` (linking a foreign platform needs that platform's toolchain/CRT — see CI).

## Quick Start

With `kylix` on your PATH, create a project and run it from its directory.

```bash
kylix new myapp
cd myapp
kylix check
kylix run
```

## CLI Commands

```bash
kylix new <name>       # Create a new project
kylix build            # Compile project or file
kylix build --wasm     # Compile to WebAssembly
kylix build --wasi     # Compile to WASI (wasip1/wasm, Go 1.21+)
kylix build --backend=llvm  # Compile via LLVM native backend
kylix build --backend=llvm --llvm-opt=2  # Optimized LLVM build (-O2)
kylix run              # Compile and run
kylix check            # Check syntax and types across files
kylix fmt              # Format source files
kylix repl             # Interactive REPL
kylix lsp              # Start LSP server (for editors)
kylix test             # Run tests (*_test.klx; --backend=llvm runs them without Go)
kylix bench            # Run benchmarks (*_bench.klx; --backend=llvm supported)
kylix doc              # Generate Markdown docs from // comments
kylix mobile help      # Standalone libraries and the flashcard example
kylix debug main.klx   # Delve debugger integration (needs dlv)
kylix add <pkg>        # Add a dependency package
kylix remove <pkg>     # Remove a dependency package
kylix publish          # Publish package to registry
kylix doctor           # Environment preflight (go / llc / clang / opt / libs)
kylix version          # Show version
kylix help             # Show help
```

### Standalone mobile libraries

Run these commands from the parent directory. The first three create, check and build a native library with a C header. Android needs the NDK. iOS needs macOS and Xcode.

The Android CI job uses NDK r26d (26.3.11579264). Run `kylix mobile doctor` to check discovery. See [NDK setup](docs/v0.18.0.md#ndk).

```bash
kylix mobile new Calc
kylix mobile check --project Calc
kylix mobile build --project Calc host
kylix mobile build --project Calc android arm64
kylix mobile build --project Calc android amd64
kylix mobile build --project Calc ios simulator
```

Edit `Calc/mobile.json` to select sources and required exports. Outputs go to `Calc/build/`. Inside `Calc`, omit `--project Calc`. The scaffold produces libraries for an existing app, without a UI or signing configuration. See the [mobile command guide](docs/MOBILE_COMMANDS.md).

On an Android 14 ARM64 emulator, KylixAdmin passed sign-in and sign-out tests. The flashcard app loaded cards, advanced to the next word, marked a word as known and excluded it from review. See [Android UI tests](docs/MOBILE_APPS.md#android-ui-tests).

On an iPhone 16 simulator running iOS 27.3, KylixAdmin passed sign-in and sign-out tests. The flashcard app loaded the first card and advanced to the next. See [iOS UI tests](docs/MOBILE_APPS.md#ios-ui-tests).

[Simulator tests](docs/v0.18.0.md#simulator-tests) run a C program against the generated library and check that `core_add(20, 22)` returns `42`.

## Examples

### Hello World
```pascal
program Hello;
begin
  WriteLn('Hello, Kylix World!');
end.
```

### Type Inference
```pascal
var count := 42;
var message := 'Inferred as string';
var ratio := 3.14;
```

### Functions
```pascal
function Add(a: Integer; b: Integer): Integer;
begin
  result := a + b;
end;

// Lambda
var square := (x: Integer) -> x * x;
```

### Classes
```pascal
class Animal
private
  var Name: String;
public
  constructor Create(name: String);
  begin
    Name := name;
  end;
  
  procedure Speak; virtual;
  begin
    WriteLn(Name, ' makes a sound');
  end;
end;

class Dog inherits Animal
public
  procedure Speak; override;
  begin
    WriteLn(Name, ' barks!');
  end;
end;
```

### Pattern Matching
```pascal
match value {
  0 => 'zero',
  1, 2, 3 => 'small',
  when value > 100 => 'large',
  _ => 'other'
};
```

### Async/Await
```pascal
async function FetchData(url: String): String;
begin
  // Async operations here
  result := 'Data from ' + url;
end;

var data := await FetchData('http://example.com');
```

### Exception Handling with ON Clause
```pascal
try
  raise Exception.Create('test');
except
  on E: Exception do
    WriteLn('Caught: ' + E.Message);
  else
    WriteLn('Unknown exception');
end;
```

### Generic Classes and Functions
```pascal
type
  TPair<T1, T2> = class
    First: T1;
    Second: T2;
  end;

function CreatePair<T>(x: T; y: T): TPair<T, T>;
begin
  Result := TPair<T, T>.Create;
end;

var
  pair: TPair<Integer, String>;
begin
  pair := CreatePair<Integer>(42, 'hello');
end.
```

### Anonymous Procedures & Functions
```pascal
// Anonymous procedure
var greet := procedure()
begin
  WriteLn('Hello!');
end;
greet();

// Anonymous function with parameters
var add := function(a: Integer; b: Integer): Integer
begin
  result := a + b;
end;
WriteLn(add(10, 20));  // 30
```

### Web Server
```pascal
program WebApp;
uses web;
var
  app: TServer;
begin
  app := web.createServer(8080);

  // Simple GET route
  app.get('/', procedure(req: TRequest; res: TResponse)
  begin
    res.send('Hello, Kylix Web!');
  end);

  // JSON API with path parameters
  app.get('/api/users/:id', procedure(req: TRequest; res: TResponse)
  var
    userId: String;
  begin
    userId := req.param('id');
    res.json(record id := userId; name := 'User ' + userId; end);
  end);

  // POST route with JSON body
  app.post('/api/users', procedure(req: TRequest; res: TResponse)
  var
    body: record name: String; email: String; end;
  begin
    req.json(body);
    res.status(201).json(body);
  end);

  // Middleware
  app.use(web.loggerMiddleware());

  // Static files
  app.static('/public', './static');

  app.listen();
end.
```

### Testing (v0.2.0+)
```pascal
// math_test.klx
unit math_test;
uses math;

procedure Setup;
begin
  // Runs before each test
end;

procedure Teardown;
begin
  // Runs after each test (defer)
end;

procedure TestAdd;
begin
  Assert(Add(2, 3) = 5, 'expected 2+3=5');
end;
```

```bash
$ kylix test --filter Add math_test.klx
  ok  TestAdd
1 passed, 0 failed (filter: "Add")
```

## Standard Library

### Web Framework (`web`)
HTTP server with routing, middleware, and request/response handling.

```pascal
uses web;

app := web.createServer(8080);
app.get('/api/users', procedure(req: TRequest; res: TResponse)
begin
  res.json(users);
end);
app.listen();
```

### Dependency Injection (`container`)
IoC container for managing dependencies with singleton, transient, and scoped lifetimes.

```pascal
uses container;

di := NewContainer;
di.RegisterSingleton('UserService', function: TUserService
begin
  result := TUserService.Create;
end);

service := di.Resolve('UserService').(TUserService);
```

### Configuration (`config`)
Load configuration from environment variables with type-safe accessors.

```pascal
uses config;

cfg := NewConfig;
cfg.SetPrefix('APP');
cfg.LoadFromEnv;

port := cfg.GetIntDefault('PORT', 8080);
debug := cfg.GetBoolDefault('DEBUG', false);
```

### Middleware (`middleware`)
Pre-built middleware for common web application needs.

```pascal
uses middleware;

app.use(NewRequestIDMiddleware.Handle);
app.use(NewLoggingMiddleware.Handle);
app.use(NewCORSMiddleware.Handle);
app.use(NewAuthMiddleware(ValidateToken).Handle);
app.use(NewRateLimitMiddleware(100, 60).Handle);
```

### Validation (`validation`)
Request validation with fluent API and common validators.

```pascal
uses validation;

validator := NewRequestValidator(req);
validator.Required(['name', 'email']);
validator.Email('email');
validator.MinLength('password', 8);

if not validator.IsValid then
  res.status(400).json(validator.Errors);
```

### ORM (`orm`)
Database ORM supporting MySQL, PostgreSQL, and SQLite with query builder and migrations.

```pascal
uses orm;

// Connect to database
dbConfig := TConnectionConfig{
  Type: DBSQLite,
  Database: './app.db'
};
db := NewDatabase(dbConfig);
orm := NewORM(db);

// Insert
data := map[string]interface{}{
  'name': 'John',
  'email': 'john@example.com'
};
id := orm.Insert('users', data);

// Query with builder
qb := orm.QueryBuilder('users');
qb.Where('age', '>', 18);
qb.OrderBy('name', 'ASC');
qb.Limit(10);
users := orm.Execute(qb);

// Find by ID
user := orm.Find('users', 1);

// Update
orm.Update('users', 
  map[string]interface{}{'id': 1},  // condition
  map[string]interface{}{'name': 'Jane'}  // data
);

// Delete
orm.Delete('users', map[string]interface{}{'id': 1});
```

### Template Engine (`template`)
HTML template rendering with layouts, partials, and custom functions.

```pascal
uses template;

engine := NewTemplateEngine;
engine.SetTemplateDir('./templates');

// Register layout
engine.RegisterLayout('main', 
  '<html><body>{{.Content}}</body></html>');

// Register partial
engine.RegisterPartial('header', '<h1>My App</h1>');

// Render with layout
view := NewView(engine);
view.With('Title', 'Home');
view.With('Message', 'Welcome!');
view.WithLayout('main');
html := view.Render('home.html');
res.HTML(html);
```

### Auto-Configuration (`autoconfig`)
Automatic configuration loading from multiple sources with environment detection.

```pascal
uses autoconfig;

config := NewAutoConfig('myapp');
config.DetectEnvironment;  // Detect from APP_ENV
config.SetConfigDir('./config');
config.AddDefaultSources;  // config.json, config.{env}.json, env vars
config.Load;

// Access configuration
port := config.GetInt('server.port');
dbHost := config.GetString('database.host');
debug := config.GetBool('app.debug');

// Environment checks
if config.IsProduction then
  // Production-specific logic
```

### File I/O (`sysutil`)
File and directory operations with a Pascal-friendly API.

```pascal
uses sysutil;

// Read/write files
content := sysutil.ReadFile('data.txt');
sysutil.WriteFile('output.txt', 'Hello, World!');
sysutil.AppendFile('log.txt', 'New line');

// File operations
if sysutil.FileExists('config.json') then
  WriteLn('Config found');

sysutil.CreateDir('new_folder');
sysutil.CopyFile('src.txt', 'dst.txt');
sysutil.DeleteFile('temp.txt');

// List files
files := sysutil.ListDir('./');
matches := sysutil.ListFiles('*.klx');

// Path utilities
fullPath := sysutil.PathJoin('dir', 'sub', 'file.txt');
dir := sysutil.PathDir('/home/user/doc.txt');
ext := sysutil.PathExt('photo.jpg');

// Line-based I/O
lines := sysutil.ReadLines('data.csv');
sysutil.WriteLines('output.csv', lines);
```

### JSON (`jsonutil`)
JSON encoding, decoding, and manipulation.

```pascal
uses jsonutil;

// Encode to JSON
jsonStr := jsonutil.JsonEncode(data);
pretty := jsonutil.JsonEncodePretty(data);

// Decode from JSON
obj := jsonutil.JsonDecodeMap('{"name": "Kylix", "version": 1}');
name := jsonutil.JsonGetString(obj, 'name');
ver := jsonutil.JsonGetInt(obj, 'version');

// Type-safe accessors
flag := jsonutil.JsonGetBool(obj, 'active');
pi := jsonutil.JsonGetFloat(obj, 'pi');
child := jsonutil.JsonGetMap(obj, 'nested');
items := jsonutil.JsonGetArray(obj, 'list');

// Validation
if jsonutil.JsonIsValid(input) then
  WriteLn('Valid JSON');

// File I/O
data := jsonutil.JsonReadFile('config.json');
jsonutil.JsonWriteFile('output.json', data);
```

### DateTime (`datetime`)
Date and time manipulation with arithmetic and formatting.

```pascal
uses datetime;

// Current time
now := datetime.Now();
WriteLn(now.FormatDateTime());  // 2024-06-15 10:30:00
WriteLn(now.FormatDate());     // 2024-06-15

// Create dates
birthday := datetime.MakeDate(1990, 5, 15);
meeting := datetime.MakeTime(2024, 12, 25, 14, 30, 0);

// Date arithmetic
nextWeek := now.AddDays(7);
nextMonth := now.AddMonths(1);
tomorrow := now.AddDays(1);

// Comparisons
days := now.DiffDays(birthday);
if now.After(deadline) then
  WriteLn('Overdue!');

// Utilities
if now.IsWeekend() then
  WriteLn('Weekend!');
if now.IsLeapYear() then
  WriteLn('Leap year');
WriteLn('Day: ' + now.DayName());
WriteLn('Month: ' + now.MonthName());

// Parsing
dt := datetime.ParseDate('2024-06-15');
dt2 := datetime.ParseDateTime('2024-06-15 10:30:00');

// Timestamps
ts := datetime.GetTimestamp();    // Unix seconds
tsMs := datetime.GetTimestampMs(); // Unix milliseconds
```

### Regular Expressions (`regex`)
Pattern matching, searching, and text manipulation.

```pascal
uses regex;

// Quick pattern checks
if regex.IsEmail('user@example.com') then
  WriteLn('Valid email');

if regex.IsNumeric('12345') then
  WriteLn('All digits');

if regex.IsURL('https://example.com') then
  WriteLn('Valid URL');

// Find and replace
match := regex.RegexFind('[0-9]+', 'Order #12345');
// match = '12345'

result := regex.RegexReplace('\s+', 'a  b  c', ' ');
// result = 'a b c'

// Compiled regex (reusable)
re := regex.RegexMustCompile('(\w+)@(\w+)');
if re.Match('user@host') then
  groups := re.Groups('user@host');
  // groups[1] = 'user', groups[2] = 'host'

// Split
parts := regex.RegexSplit(',', 'a,b,c,d');
// parts = ['a', 'b', 'c', 'd']

// Extract all numbers
nums := regex.ExtractNumbers('Room 42, Floor 3, Building 7');
// nums = ['42', '3', '7']
```

### HTTP Client (`httpclient`) — v0.3.0-alpha

One-shot HTTP helpers and a reusable client with header support.

```pascal
uses httpclient;

// One-shot GET
body := HttpGet('https://api.example.com/data');

// One-shot POST with JSON response
resp := HttpGetJSON('https://api.example.com/items');

// Reusable client with custom headers
client := NewHttpClient('https://api.example.com');
client.SetHeader('Authorization', 'Bearer ' + token);
body := client.Get('/users');
WriteLn(IntToStr(client.StatusCode()));
```

### WASI (`wasi`) — v0.3.0-alpha

Portable system interface for WASI runtimes (Wasmtime, Node.js, Cloudflare Workers). The Go path uses `kylix build --wasi` (`GOOS=wasip1`). For logic without the DOM, use `kylix build --backend=llvm --target wasi/wasm32`. See [docs/WASI.md](docs/WASI.md).

```pascal
uses wasi;

begin
  WriteLn('Hello from WASI!');
  WriteLn('Arg count: ' + IntToStr(ArgCount()));
  WriteLn('First arg: ' + Arg(0));

  var val := GetEnvOrDefault('PORT', '8080');
  WriteLn('PORT=' + val);

  var ms := ElapsedMs();
  WriteLn('Elapsed: ' + IntToStr(ms) + ' ms');
end.
```

### KylixBoot Framework (`boot`) — v0.3.1+

Spring Boot–style web framework: router with path params, DI container, graceful shutdown, env-var configuration, and built-in middleware.

```pascal
program HelloBoot;
uses boot;

begin
  // Register routes via global shortcuts
  boot.GET('/', procedure(req: TRequest; res: TResponse)
  begin
    res.Send('Hello, KylixBoot!');
  end);

  boot.GET('/users/:id', procedure(req: TRequest; res: TResponse)
  begin
    res.JSON(record id := req.Param('id'); end);
  end);

  // Built-in middleware
  boot.Use(boot.Logger());
  boot.Use(boot.Recover());
  boot.Use(boot.CORS());

  // Graceful shutdown built in
  boot.Listen(':8080');
end.
```

Container support:

```pascal
// DI container
container := boot.NewContainer();
container.RegisterSingleton('UserService', TUserService);
container.RegisterTransient('Request', TRequestScope);

// Reflection-based injection
container.Inject(controller);
```

23 unit tests in `pkg/boot/`; declarations in `stdlib/klx/boot.klx`.

### KylixBoot Annotations — v0.3.2+

The compiler now auto-wires the whole stack from annotations, so you no longer call `boot.GET` by hand:

```pascal
program App;
uses boot, orm;

[Entity('users')]
type
  TUser = class
    [PrimaryKey]
    Id: Integer;
    [Column('email')]
    Email: String;
  end;

[Repository(TUser)]
type
  TUserRepository = class
    [Query('SELECT * FROM users WHERE email = ?')]
    function ByEmail(email: String): TUser;
  end;

[Service]
type
  TUserService = class
    [Inject]
    Repo: TUserRepository;
    function Greeting(): String;
    begin result := 'hello from service'; end;
  end;

[Controller('/api')]
type
  TUserController = class
    [Inject]
    UserService: TUserService;

    [Get('/hello')]
    [Authenticated]
    function Hello(req: TRequest): TResponse;
    begin
      result := BootText(200, self.UserService.Greeting());
    end;

    [Get('/users')]
    [Role('admin')]
    function Users(req: TRequest): TResponse;
    begin
      result := BootJSON(200, record ok := true; end);
    end;
  end;

begin
  WriteLn('KylixBoot annotations ready');
end.
```

What the compiler generates before your `main()`:

- singletons for `[Service]`/`[Component]` classes + `BootRegisterInstance`
- `TUser.ToRow()` / `FromRow()` mapping helpers
- `TUserRepository.FindAll/FindById/Save/DeleteById` + the `ByEmail` query body
- typed `[Inject]` field assignments
- route closures registered via `BootGET`/`BootPOST`, with `BootEnforceAuth`/`BootEnforceRole` guards injected for `[Authenticated]`/`[Role]`

Bad annotations fail before codegen with `KLX207`–`KLX213` (duplicate routes, invalid args, unsupported handler signatures, missing inject targets, invalid validation/security/ORM usage).

See `examples/complete-tutorial/12_special_features/example42..47` for runnable demos.

### Annotation Syntax (`[Attribute]`) — v0.3.1+

Annotations attach metadata to classes, types, functions, and fields — the foundation of declarative APIs (route registration, ORM mapping, DI, validation).

```pascal
[Controller('/api/users')]
type
  TUserController = class
    [Inject]
    UserRepo: TUserRepository;

    [Get('/')]
    function ListUsers(req: TRequest): TResponse;
    begin
      result := req.JSON(UserRepo.FindAll());
    end;

    [Post('/'), Authenticated]
    function CreateUser(req: TRequest): TResponse;
    begin
      var user := req.Body<TUser>();
      UserRepo.Save(user);
      result := req.Created(user);
    end;
  end;

[Entity('users')]
type
  TUser = class
    [Column('id'), PrimaryKey]
    Id: Integer;
    [Required, Email]
    Email: String;
  end;
```

Annotations parse at the AST level (`ast.Attribute`), attach to `ClassDecl`/`TypeDecl`/`FunctionDecl`/`VarDecl`, and are designed for v3.2's auto-route registration + ORM code generation.

### Standard library units written in Kylix

These units live in `stdlib/src`. Pass the required unit files to the compiler before the program file.

| Module | Examples |
|---|---|
| `strutil` | Reverse, StartsWith, EndsWith, Contains, PadLeft, PadRight |
| `mathutil` | Abs, Min, Max, Pow, Gcd, Lcm, Factorial, IsPrime |
| `arrayutil` | Sum, Product, MinValue, MaxValue, Contains, IndexOf, Reverse |
| `collections` | TIntList with Count, Get, Add, Clear, IsEmpty, Sum |

```pascal
uses strutil, mathutil;

WriteLn(Reverse('hello'));      // olleh
WriteLn(IsPrime(17));            // true
WriteLn(Pow(2, 10));             // 1024
WriteLn(PadLeft('42', 5, '0'));  // 00042
```

## Language Reference

### Types
- `Integer` - 64-bit integer (maps to Go's `int64`)
- `Real` - 64-bit float (maps to Go's `float64`)
- `Boolean` - Boolean value
- `String` - String value
- `Char` - Single character (maps to Go's `byte`)

### Operators
- Arithmetic: `+`, `-`, `*`, `/`, `div`, `mod`
- Comparison: `=`, `<>`, `<`, `>`, `<=`, `>=`
- Logical: `and`, `or`, `not`, `xor`
- Assignment: `:=`, `=`

### Control Structures
- `if/then/else`
- `while/do`
- `for/to/downto`
- `for/in` (foreach)
- `repeat/until`
- `case/of`
- `match` (pattern matching)
- `try/except/finally`

### Declarations
- `var` - Variable declaration
- `const` - Constant declaration
- `type` - Type declaration
- `function` - Function with return value
- `procedure` - Procedure (no return value)
- `class` - Class declaration
- `interface` - Interface declaration

## Project Structure

The host compiler lives in `cmd/kylix` and `pkg/compiler`. The self-hosted compiler lives in `src`.

```text
kylix/
├── cmd/kylix/
├── token/  lexer/  ast/  parser/  generator/
├── pkg/
│   ├── compiler/  llvmgen/  mobile/  wasi/
│   ├── lsp/  formatter/  docgen/  i18n/
│   ├── project/  pkgmgr/  repl/  testrunner/
│   └── boot/  openapi/
├── src/
├── stdlib/
├── apps/
│   ├── admin/  shared/  android/  ios/
│   └── vocab/
├── vscode-ext/  jetbrains-plugin/
├── registry/
└── examples/  benchmarks/  scripts/  docs/
```

## Editor Integration

### Completion and debugging

Type `uses cry` to suggest `crypto`. After `uses sysutil;`, type `FileEx` to suggest `FileExists`. For a local class instance, type `p.` to see its members. From the repository root, use Delve to break on line 5 or build a debug executable without Delve.

```bash
kylix debug --break 5 examples/hello.klx
kylix debug --build-only ./hello-debug examples/hello.klx
```

Use `continue` to reach the breakpoint and `next` to step. The output path must be new. For IDE attachment, `kylix debug --headless main.klx` listens on `127.0.0.1:2345`.

### VS Code

In the extension from this tree, choose **Kylix: Debug at Cursor** on an executable line to start Delve in the terminal.

The `vscode-ext/` directory contains a full VS Code extension with:
- Syntax highlighting
- Language configuration (brackets, comments, folding)
- LSP client integration

```bash
cd vscode-ext
npm install
# Press F5 in VS Code to launch extension
```

### JetBrains IDEs (IntelliJ / GoLand, v0.6.7)
The `jetbrains-plugin/` directory contains a full Gradle Kotlin plugin (IC 2024.3+):
- TextMate syntax highlighting (`.klx` files)
- LSP4IJ bridge to `kylix lsp` — completion, go-to-definition, rename, formatting, error highlighting
- 25 live templates (prog/func/class/controller/...)
- Kylix run configuration

```bash
cd jetbrains-plugin
./gradlew buildPlugin
# Install the zip from build/distributions/ via Settings → Plugins → Install Plugin from Disk
```
See `jetbrains-plugin/README.md` for the full manual.

### Other Editors
Kylix LSP supports any editor with LSP client:
```json
{
  "command": ["kylix", "lsp"],
  "filetypes": ["kylix"]
}
```

## Documentation

- [Beginner's Guide (Chinese)](docs/TUTORIAL_FOR_BEGINNERS_CN.md) - Zero-to-productive tutorial for first-time users
- [Getting Started](docs/GETTING_STARTED.md) - Environment setup and first steps
- [IDE User Manual](docs/KYLIX_IDE_USER_MANUAL.md) - Complete CLI and editor guide
- [Developer Guide](docs/KYLIX_DEV_GUIDE.md) - Architecture, internals, and contributing
- [Tools Explained](docs/KYLIX_TOOLS_EXPLAINED.md) - Beginner-friendly tool descriptions
- [KylixAdmin Development Guide (Chinese)](docs/ADMIN_DEV_GUIDE_CN.md) - run the admin console and add your own tables
- [KylixAdmin Deployment Guide](docs/ADMIN_DEPLOY.md) - single-binary deployment, sqlite/postgres, systemd/Docker
- [Web Framework Guide](docs/WEB_FRAMEWORK.md) - Web server and REST API development
- [ORM Guide](docs/ORM_GUIDE.md) - Database ORM and query builder
- [Template Engine Guide](docs/TEMPLATE_GUIDE.md) - HTML template rendering
- [LLVM Backend](docs/llvm-backend.md) - Native backend internals
- [Self-Hosting Dev Guide](docs/SELFHOSTING_DEV_GUIDE.md) - How the bootstrap compiler works
- [Mobile sample apps](docs/MOBILE_APPS.md) - Android / iOS shells, shared Kylix core, local verify commands
- [Beginner mobile tutorial (Chinese)](docs/MOBILE_TUTORIAL_CN.md) - flashcards with `kylix mobile doctor / check / serve / build`
- [`kylix mobile` commands](docs/MOBILE_COMMANDS.md) - doctor / check / serve / build (introduced in v0.16.0)
- [Mobile DX notes](docs/MOBILE_DX.md) - v0.16.0 acceptance record
- [WASI / wasm32](docs/WASI.md) - LLVM `wasm32-unknown-wasi` pure-logic target and the Go wasip1 import table

## Roadmap

Builds from this tree report `0.19.0`. `kylix mobile doctor / check / serve / build` drives the flashcard example (`apps/vocab`); a pinned `ANDROID_NDK_HOME` is not replaced by `ANDROID_NDK_ROOT`. Beginner steps are in [docs/MOBILE_TUTORIAL_CN.md](docs/MOBILE_TUTORIAL_CN.md). Android and iOS sample shells still share `apps/shared/mobilecore.klx` and talk to KylixAdmin JSON routes ([mobile guide](docs/MOBILE_APPS.md)). CI gates Android `.so` and iOS `.a` artifacts, the vocab mobile commands, and LLVM `wasm32-unknown-wasi` (`--target wasi/wasm32`, [WASI guide](docs/WASI.md)). AES/PBKDF2 and httpclient stay unavailable on android/ios. Simulator and device taps are still manual. Next: **1.0.0**. The full roadmap lives in [ROADMAP.md](ROADMAP.md).

## Cross-Platform Compilation

Kylix compiles to Go source, then uses Go's built-in cross-compilation to produce native binaries for any platform — no virtual machine, no runtime installation required on the target machine.

### How it works

```
your .klx file
    ↓  kylix build  (transpile Pascal → Go)
generated .go file
    ↓  go build     (compile Go → native binary)
native executable
```

### Build for different platforms

```bash
# Linux (Intel/AMD)
kylix build --target=linux/amd64 main.klx

# Windows (Intel/AMD)
kylix build --target=windows/amd64 main.klx

# macOS Apple Silicon (M1/M2/M3)
kylix build --target=darwin/arm64 main.klx

# macOS Intel
kylix build --target=darwin/amd64 main.klx

# Linux ARM (Raspberry Pi, cloud ARM)
kylix build --target=linux/arm64 main.klx

# WebAssembly (browser/Node.js)
kylix build --wasm main.klx
kylix build --wasm --tinygo main.klx
```

All cross-compilation runs on your local machine — no remote build servers needed.

End users can run native binaries without installing Go or Kylix. Applications may require native libraries such as OpenSSL or SQLite.

### LLVM Native Backend (v0.3.0-alpha → v0.9.0)

Kylix has an experimental LLVM backend that generates native binaries directly from the AST, bypassing the Go toolchain entirely.

```bash
# Compile via LLVM (requires llc + clang installed)
kylix build --backend=llvm main.klx

# Apply LLVM optimization passes (-O0 / -O1 / -O2 / -O3)
kylix build --backend=llvm --llvm-opt=2 main.klx
```

Pipeline: AST → LLVM IR (`.ll`) → object file (`.o`) → native binary via `llc` + `clang`. The Go backend remains the default for production use.

**Milestone 1 + Phase 1 (v0.3.1) support:**
- All scalar types, arithmetic/comparison/logic, control flow, functions
- Classes with vtable dispatch
- **Static arrays** (`array[1..N] of T` → `alloca [N x T]`)
- **Dynamic arrays** (`array of T` → `{ ptr, i64, i64 }` slice struct)
- Pascal 1-based indexing automatically converted to LLVM 0-based
- LLVM optimization passes via `--llvm-opt=N` (`llc -O=N`)

```pascal
program Arrays;
var
  fixed: array[1..5] of Integer;
  dyn: array of Integer;
  i: Integer;
begin
  for i := 1 to 5 do fixed[i] := i * i;
  WriteLn(fixed[3]);  // 9
end.
```

Since Milestone 2, the LLVM backend also covers interfaces (fat pointers), generic class monomorphization, exceptions, lambdas/closures, Variant, DWARF debug info, and the KylixBoot annotation auto-wiring — see the LLVM backend page in `docs/` for details.

### LLVM stdlib (real IR implementations, v0.4.2 → v0.9.0)

The LLVM backend compiles stdlib-heavy programs **without Go**. Modules with real IR implementations:

- **db** — DbOpen / DbOpenSQLite / DbClose / DbExec / DbQueryScalar / **DbQueryRows** (rows as `array of Variant`, each row a map; read columns with `row['col']`)
- **websocket** (v0.6.4) — full RFC 6455 client + server: WsDial / WsAccept / WsSend / WsRecv / WsClose (text frames, ping/pong auto-answer)
- **jwt** (v0.6.3) — HS256 JwtSign / JwtVerify (byte-identical to the Go backend)
- httpclient, sysutil, datetime, jsonutil, crypto, encoding, cache, boot, regex, net (TCP)

```pascal
// db.DbQueryRows — each row is a map (column name → value)
var rows := DbQueryRows(db, 'SELECT name, age FROM users');
var row  := rows[0];
WriteLn(row['name']);   // variant-map indexing (v0.6.4)
```

```pascal
// websocket — RFC 6455 client (connect to an external echo server)
var ws := WsDial('127.0.0.1:8080', '/echo');
WsSend(ws, 'hello');
WriteLn(WsRecv(ws));    // echoes back from the server
WsClose(ws);
```

### WASI Target (v0.3.0-alpha)

Compile Kylix programs to run in WebAssembly System Interface runtimes (Wasmtime, Node.js, Cloudflare Workers):

```bash
# Standard WASI via Go 1.21+ (GOOS=wasip1 GOARCH=wasm)
kylix build --wasi main.klx

# Size-optimized via TinyGo (~30 KB vs ~3 MB)
kylix build --wasi --tinygo main.klx

# LLVM wasm32-unknown-wasi (no Go runtime, no DOM)
kylix build --backend=llvm --target wasi/wasm32 main.klx
```

Use the `wasi` stdlib module for portable I/O:

```pascal
uses wasi;

begin
  WriteLn('Running in WASI!');
  WriteLn('Args: ' + IntToStr(ArgCount()));
end.
```

### Supported targets

| OS | Architecture | `--target` value |
|----|-------------|-----------------|
| Linux | x86-64 | `linux/amd64` |
| Linux | ARM64 | `linux/arm64` |
| Windows | x86-64 | `windows/amd64` |
| macOS | x86-64 | `darwin/amd64` |
| macOS | Apple Silicon | `darwin/arm64` |
| WebAssembly | wasm | `--wasm` (optionally `--tinygo`) |
| WASI | wasip1/wasm | `--wasi` (optionally `--tinygo`) |
| WASI (LLVM) | wasm32 | `wasi/wasm32` (`--backend=llvm`; aliases `wasm`, `wasm32`, `wasi`) |
| Android | ARM64 (API 30) | `android/arm64` |
| Android | x86-64 | `android/amd64` (alias `android/x86_64`) |
| iOS | ARM64 (iOS 16) | `ios/arm64` |
| iOS Simulator | ARM64 | `ios/simulator-arm64` |

Android and iOS rows are LLVM triples (`--backend=llvm`, see `tripleFor` in `pkg/llvmgen/compile.go`): `aarch64-linux-android30`, `x86_64-linux-android30`, `arm64-apple-ios16.0.0`, `arm64-apple-ios16.0.0-simulator`. Linking Android needs the NDK (`FindAndroidNdk`, `ANDROID_NDK_HOME` / `ANDROID_NDK_ROOT`). Linking iOS needs a macOS host with Xcode (`xcrun`). The Go backend forwards `--target os/arch` to `GOOS`/`GOARCH`; `simulator-arm64` is not a Go architecture. The LLVM WASI row is `wasm32-unknown-wasi` and does not import DOM; `--wasm` remains `GOOS=js`. Details: [docs/EXPORT_C_ABI.md](docs/EXPORT_C_ABI.md), [docs/WASI.md](docs/WASI.md).

---

## Changelog

Recent releases (see [CHANGELOG.md](CHANGELOG.md) for the full history):

| Version | Highlights |
|---------|------------|
| v0.19.0 | Lexer and standard library performance, JSON array access |
| v0.18.0 | Standalone mobile libraries, contextual completion, source breakpoints and emulator tests |
| v0.17.0 | Compiler diagnostics, standard library lookup, bootstrap exit codes and LLVM linking |
| v0.16.0 | `kylix mobile` doctor/check/serve/build for `apps/vocab`; a wrong `ANDROID_NDK_HOME` does not fall through to `ANDROID_NDK_ROOT`; iOS targets on a non-macOS host fail before writing a `.a`; CI covers vocab doctor/check, both Android ABIs, and a vocab simulator `.a`; beginner tutorial rewritten around the commands |
| v0.15.0 | Sample Android/iOS shells (shared `mobilecore.klx`, multi-device JWT refresh, EncryptedSharedPreferences/Keychain), CI gates for Android `.so` and iOS `.a`, LLVM `wasm32-unknown-wasi` (`--target wasi/wasm32`), android/ios stdlib branches (portable SHA-256/MD5, per-target sqlite; no libcurl/OpenSSL/libpq) |
| v0.14.0 | Compiler multi-platform: `[Export]` / `[Export('c_symbol')]` C ABI on both backends, `kylix_free`, `--shared` (`.so`/`.dylib`/`.dll` and `.o`/`.a`) on the LLVM backend, Android/iOS triples (`android/arm64`, `android/amd64`, `ios/arm64`, `ios/simulator-arm64`) |
| v0.13.0 | KylixAdmin H5: installable PWA (manifest, service worker, 192/512 icons, `≤900px` cards) and login rate limiting (20 failures / 15 min / IP → 429) |
| v0.9.0 | 1.0.0-rc polish: KylixBoot completion (Session/CSRF/upload/Download/pagination/layout), bootstrap boot server (example60 E2E), stdlib IR rebake loop, CI green on 3 platforms + perf gate + API stability freeze |
| v0.12.0 | KylixAdmin P5: pure-Kylix SQL dialect layer + **libpq backend for the LLVM form** (same Kylix source on sqlite or postgres, four-form byte-identical E2E), `[Entity]`-driven table creation and incremental migration, `[Embed]` file baking for a single self-contained binary |
| v0.11.0 | KylixAdmin P3+P4: generic CRUD engine driven by `[Entity]` metadata (compiler-emitted on both backends, `entitymeta` module), dashboard with a zero-dependency SVG chart, personal centre, self-contained UI design system with a three-state theme; 22-scenario dual-backend E2E |
| v0.10.0 | KylixAdmin P0+P2: Boehm GC for the LLVM backend (`--gc=boehm`, issue #1) + admin authentication & RBAC (PBKDF2/session/lockout/RBAC/audit, 15 routes, dual-backend E2E as a CI job) |
| v0.8.0 | Self-hosted stdlib: pure-Kylix stringutil (3 backends one source), per-request arena, htab magic-check hardening |
| v0.7.2 | CI all green + selfrepro on the real --emit-llvm IR chain + LLVM class-method multi-returns + Boot* single-source table |
| v0.7.1 | Windows first-class: pure-Kylix regex engine, Winsock networking, --target windows cross-linking (llvm-mingw) |
| v0.7.0 | Web page development + web framework: `error` type, pure-Kylix template engine, page-render APIs, Redirect + custom error pages, example60 server E2E; tutorials 54/54 on both backends |
| v0.6.9 | Bootstrap no-Go loop: stdlib IR baking, gen2 native compiler, IR fixed point (gen1≡gen2≡gen3), tutorial sweep 51/51 |
| v0.6.8 | Boot server hardening (POST body / req.JSON / real JWT validation) + stdlib completion + JetBrains polish |
| v0.6.7 | JetBrains plugin (TextMate + LSP4IJ + live templates) + install manual — ROADMAP #9 done |
| v0.6.6 | Boot HTTP server (real HTTP/1.1, no Go needed) + stdlib: JWT claims, cache TTL, HttpGetJSON, UrlEncode |
| v0.6.5 | WS loopback + hand-rolled SHA-1 + 30× faster LLVM -O0 builds |
| v0.6.4 | DbQueryRows (Variant map rows) + complete websocket (RFC 6455) |
| v0.6.3 | jwt dual-end real implementation + bundled LLVM distribution |
| v0.6.2 | Cross-platform: target triples, Linux 51/51, kylix doctor, test/bench --backend=llvm |
| v0.6.1 | KylixRT: kylix run with no Go toolchain (auto backend) |
| v0.6.0 | Performance benchmarks + LLVM -O2 verification (575 ms vs 11.5 s) |

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

## License

MIT License
