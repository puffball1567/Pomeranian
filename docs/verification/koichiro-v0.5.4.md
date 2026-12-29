# Koichiro v0.5.4 verification

Koichiro [v0.5.4](https://github.com/puffball1567/koichiro/releases/tag/v0.5.4)
resolves to `cd5ec18429a617f4eb8e7e60f78c10de6af2665c`. The comparison
used the [verified v0.5.3 baseline](koichiro-v0.5.3.md).
The v0.5.4 binaries report `koichiro 0.5.4 (Ubuntu clang version 14.0.0-1ubuntu1.1)`.
The local build used Nim 2.2.10, checksums 0.2.2 and `-d:release` from
the tagged source. The eight reduced cases produced identical findings,
coverage and scope with the local binary and the Linux CI binary.

| Artifact | SHA-256 |
| --- | --- |
| Executable built from the tag | `a869c78d89195809e90d883565a5b96abc88df333038b97fbb54b7585b92238d` |
| Official Linux x86-64 archive | `7f57d438f51def635a3505788efdff45bad2e56abee191012a571141e3717039` |
| Official executable | `b8f9575ba7643acbd6c71132e3e347c617b1e032f292ea22230cffa670ae77fe` |

The release archive matches the [Linux CI artifact](https://github.com/puffball1567/koichiro/actions/runs/51621047313)
byte for byte and matches the published `SHA256SUMS`. The installer verifies
the archive and extracted executable. The reports still use schema version 1.
The directive inventory matched 59 native names and 52 source forms.

## Pomeranian checks

- The pre-compilation gate on 256 frontend translation units reported
  110 modeled memory functions, 33 verified functions and zero Red findings.
  Ownership, bounds and initialization checks covered the complete source set.
- The development bundle passed the bootstrap, CLI, analysis axes and
  audited import verification suites. The CLI suite stopped on ten Red
  controls. The axes and audited import suites also rejected incomplete
  reports and unsafe contract overrides.
- Four C import fixtures matched handwritten C using the official checker.
  ASan, UBSan, LSan and Valgrind passed on those fixtures. The ordinary
  bootstrap smoke checks also matched the handwritten C++ results.
- The generated Box RAII example matched the handwritten C++ output of
  `42` and passed ASan, UBSan, LSan and Valgrind with the official checker.
  Its ten rejection controls and the native use-after-move control passed.
- The Go regression suite passed for 26 packages. The installer test
  accepted the official archive and rejected modified files. Nine focused
  KIR ownership cases passed using the versioned development checker.
- The generated adoption and terminal examples still stop at the checker
  before C++ compilation. They exercise the cases below.

## Diagnostic comparison

| C++ case | v0.5.3 | v0.5.4 |
| --- | --- | --- |
| Copy or move a local element into the same vector | `USE_AFTER_MOVE` | Accepted |
| Consume a by-value `std::unique_ptr` | `CONTRACT_NOT_HONORED`, `LEAK_ON_THROW` | Accepted |
| Return a by-value `std::unique_ptr` | `CONTRACT_NOT_HONORED` | Accepted |
| Call a function declared `[[noreturn]]` from a function-scope terminal label | `CONTRACT_NOT_HONORED` | Accepted |
| Adopt a raw pointer into a vector through a temporary owner | `CONTRACT_NOT_HONORED`, `LEAK_ON_THROW` | Same findings |
| Jump forward within the same nested block to a terminal label | `UNSTRUCTURED_GOTO` | Same finding |
| Return `get()` from a local unique owner | Accepted | `DANGLING_RETURN` |
| Discard the result of `release()` | Accepted | `LEAK` |

The remaining cases exit with status 1. Save the examples separately
and run `koichiro --format=json example.cpp -- -std=c++20`. The failing
examples and the static controls were analyzed without execution.

### Temporary owner passed to `push_back`

The temporary takes ownership before insertion and destroys the object
if insertion throws. Koichiro reports the unfulfilled contract at
line 5 and the exceptional leak at line 6.

```cpp
// @koichiro file
#include <memory>
#include <vector>
// @adopts(p)
void store(std::vector<std::unique_ptr<int>>& values, int* p) {
  values.push_back(std::unique_ptr<int>(p));
}
```

### Forward jump inside the same nested block

The jump stays in its own block and ends at `std::abort()`.
Koichiro reports `UNSTRUCTURED_GOTO` at line 5.

```cpp
// @koichiro file
#include <cstdlib>
int f(bool stop) {
  if (stop) {
    goto terminal;
    // @goto_noreturn
    terminal:
    std::abort();
  }
  return 42;
}
```

### Parenthesized call to a terminal function

A function-scope label removes the nested-jump issue from this example.
Koichiro reports `CONTRACT_NOT_HONORED` at line 8. Changing the call to
`stop();` passes with both v0.5.4 binaries.

```cpp
// @koichiro file
#include <cstdlib>
[[noreturn]] void stop() noexcept;
int f(bool fail) {
  if (fail) goto terminal;
  return 42;
  // @goto_noreturn
terminal:
  (stop)();
}
```
