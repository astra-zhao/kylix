# Bootstrap Compiler (main_self) Usage

The bootstrap compiler is the Kylix compiler compiled **from its own Kylix
source** (`src/*.klx`, 9 files) through the LLVM backend — a pure native
binary with **no Go dependency at runtime** (v0.6.9 no-Go closed loop;
gen1 ≡ gen2 ≡ gen3 byte-identical IR fixed point).

## Where to get it

Prebuilt per-platform bootstrap tarballs ship with every GitHub Release
(since v0.7.0) — `gh release download v0.7.0` or the Releases page. To
build it yourself, see `docs/SELFHOSTING_DEV_GUIDE.md`.

## What's in the archive

- `main_self` — the bootstrap compiler (native binary)
- `USAGE.md` — this file

## Requirements and exit status

Starting with v0.17.0-dev, the bootstrap compiler no longer needs OpenSSL,
SQLite or curl merely to store the embedded standard library IR. Programs that
call those libraries still need the corresponding native libraries at link time.

Use `--emit-llvm` with at least one input. The old Go output mode is retired.
The compiler writes diagnostics to stdout. Check the exit status before using
the output as IR.

| Status | Meaning |
| --- | --- |
| 0 | Successful IR emission |
| 1 | Unreadable or empty input, or a parse error |
| 2 | Missing input after `--emit-llvm`, or the retired Go output path after parsing valid inputs |

## Usage

```bash
set -e
./main_self --emit-llvm program.klx > program.ll
clang program.ll -o program -lm

# Pass required units before the entry point.
./main_self --emit-llvm myunit.klx main.klx > main.ll
```

## Rebuilding the compiler from itself

Run from the repository root with Bash and a host CLI built from this tree.

```bash
set -e
files=(src/{token,error,ast,lexer,parser,generator,stdlib_ir,llvmgen,main}.klx)
./kylix build --backend=llvm -o main_self "${files[@]}"
./main_self --emit-llvm "${files[@]}" > gen1.ll
clang -O1 gen1.ll -o gen2 -lm
./gen2 --emit-llvm "${files[@]}" > gen2.ll
cmp gen1.ll gen2.ll
bash scripts/test_frontend_parity.sh ./kylix ./gen2
```

The Linux CI job uses LLVM 19 with mem2reg and llc. See the
[self-reproduction job](../.github/workflows/ci.yml) for its exact commands.
