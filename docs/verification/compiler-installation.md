# Compiler installation verification

## Go module installation

On 2026-12-18, a local Go module proxy on Linux x86-64 served a candidate
tag under `github.com/puffball1567/pomeranian`. With Go 1.26.10, `go install`
with the candidate tag and `go run` with `@latest` both ran `pomec` from
outside the source tree and reported the candidate version.

The installer regression tests cover selecting the Go launcher's release,
an explicit release override, legacy module paths in older releases and
rejection of modified release sources before building.

The native build used the official Koichiro v0.4.4 binary from commit
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, SHA-256
`8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2`.
The positive control passed, and 252 frontend translation units passed
the gate with zero Red findings before C++ compilation started.
The Go launcher installed this candidate from the local checkout into a
temporary managed directory. The selected compiler reported the candidate
version, passed `pomec doctor` with Clang 14.0.0, and printed `42` from the
quickstart. The temporary launcher, managed bundle and caches were removed.

## v0.3.1 installation

2026-12-17 · Linux x86-64 · Go 1.26.10 · Clang 14.0.0 ·
[Installation guide](../compiler-installation.md) ·
[Native smoke report](compiler-installation-smoke.json)

### Checked build

The [official Koichiro 0.4.4 release](https://github.com/puffball1567/koichiro/releases/tag/v0.4.4)
resolves to commit `c7d83e383290f446916c45ff8b383e33d7d84fb3`. The installer
selected its published Linux x86-64 build. This executable has a different
digest from the [locally built checker](koichiro-v0.4.4.md).

| Input | SHA-256 |
| --- | --- |
| Official Koichiro archive | `648e30ac6457839a55a5f3df1483cbd520898977adfeb64a636602ffd7d734b8` |
| Official Koichiro executable | `8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2` |
| Locally built pomec 0.3.1 | `cb96732449fc2ecb55d99b09fda0a47d30465cd30b621d7677add31a6ccffac0` |

The separate development revision `6ad5259df5cbccf4a309ab687491b37d20b8b694`
included coverage reporting and loop increments on continue paths.
Local IR ownership and diagnostic changes were reviewed separately.
The installation used the official release throughout.

The installer downloaded and checked the archive. After an interrupted
build it reused the checked executable and completed a six-job build.
The positive control passed. All 252 frontend translation units reported
file-wide ownership, bounds and initialization checks before compilation.
Koichiro reported 105 memory functions, 26 verified and zero Red. These
counts leave some paths unverified.

### Results

- A clean per-user installation in a directory with spaces passed
  `pomec doctor`. Repeating the installer selected the existing build.
- The GitHub release list identified v0.3.0 as a prerelease. An update
  check from v0.2.0 detected v0.3.0 with `--prerelease`. Applying the
  update selected the retained v0.3.0 bundle.
- The [public CLI test](../../scripts/verify-toolchain.py) switched between
  v0.3.0 and v0.3.1 offline. The quickstart printed `42`. Changing the
  inactive frontend prevented activation and left v0.3.1 selected.
  The removal preview preserved both versions. Removal of the active
  version alone was rejected. Removing the inactive release kept the
  selected compiler usable. Full removal worked with either version
  selected and preserved an unrelated file beside the launcher.
- File-level tests covered cancellation, changed files, extra files,
  replaced symlinks, external checkers, invalid inventories and concurrent
  access. An isolated fixture exercised removal of a managed checker.
- The remote build test used local stand-ins for Git and Go. The matching
  source inventory reached the requested bootstrap. An extra implementation
  file stopped the update before bootstrap. A fresh build of a remote
  v0.3.1 tag was outside this test.
- All 18 relocated-bundle executions matched the handwritten C++ outputs.
  The three examples passed UBSan, ASan with UBSan and full Valgrind at O0
  and O2. All six Valgrind runs reported zero errors and zero bytes at exit.

## C ABI packages

The [package test](../../scripts/verify-c-abi-package.py) used the same
compiler, frontend and checker digests as the checked build. Koichiro
checked the generated implementation and the C11 clients before compilation.

- A shared library with 12 exports passed signed and unsigned 8/16/32/64-bit
  boundary checks, float and double round trips, byte normalization for
  booleans and a void call. A separate instrumented executable built from the
  emitted implementation and the C client passed ASan with leak detection
  enabled and UBSan. Linux LeakSanitizer required a host without ptrace
  restrictions.
- Both relocated packages installed the same C declarations as
  `pomec emit -cabi-header`. The static archive retained its C++ header.
  A C-only CMake project linked the shared package. Its three defined
  dynamic symbols were `sample_add`, `sample_half` and `sample_invert`.
  Both clients printed `C ABI OK` and passed full Valgrind leak checks.
- Shared builds without C exports, with a reserved symbol, or with an
  unsupported array or string parameter were rejected before publishing.
  Package tests also checked rejection of changed or missing headers
  and a Red checker report.

The focused tests for the seven packages listed below passed. A separate
`go test ./internal/...` run exceeded the default time limits in
`compiler`, `cppbindings` and `cppfrontendtest`. The interrupted byte-slice
and namespace-alias cases passed in isolation. The two aggregate bit-cast
examples matched handwritten C++ through the public CLI at O0 and O2.
These checks do not establish a complete regression pass.

## Reproduce

Set `current` and `previous` to the absolute directories of two trusted
bundles and `checker` to the executable recorded for the current build.

```sh
go test -buildvcs=false -count=1 ./internal/toolchain ./internal/nativebuild \
  ./internal/projectconfig ./internal/buildcli ./internal/sourcecompiler \
  ./tools/pomec ./tools/coverage-report
python3 -B scripts/verify-c-abi-package.py --driver "$current/pomec" --koichiro "$checker"
python3 -B scripts/verify-toolchain.py --current "$current" --previous "$previous"
python3 -B scripts/verify-bootstrap.py --bundle "$current" \
  --koichiro "$checker" --report build/compiler-installation-smoke.json
```
