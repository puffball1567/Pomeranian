# Project workflow verification

## Cache with an explicit source file

On 2026-12-24, a project with `"cache": true` reused its checked object
on a second bare `pomec run` with both the installed 0.3.2 and the development
driver. Passing `main.pome` alone selected standalone mode. Before the change,
combining the filename with `--cache` failed project discovery.

The [workflow test](../../scripts/verify-project-workflow.py) verified
`pomec run main.pome --cache` against a project containing Pomeranian and
C++. The command reused both verified objects and printed `42`. Editing the
Pomeranian entry caused a fresh Koichiro check and compilation, reused the
bridge object, and printed `43`. Editing the bridge header rebuilt the
bridge and reused the program object. The test also confirmed that local
project discovery still requires approval to run prebuild scripts.
Valgrind reported zero errors and zero bytes in use at exit.

The test used Clang 14 on Linux x86-64, the checked native frontend and a
Koichiro 0.5.2 release build from revision
`e4a105bd9106d72494cb11da174cb71cbab6d902` with SHA-256
`5cf9206c5e4ad9d32830bdc1521ca8cb6b341217536ae4be75cc6c35599f84c4`.
The Koichiro development checkout at
`4b4e095bc073c9d46c4b93b8fac14539dc4c7676` had newer call, ownership
and exception analysis changes. Verification used the release build.

## Earlier project workflow results

2026-12-16 · Linux x86-64 · [User guide](../project-workflows.md) ·
[Mixed project results](project-workflow.json) ·
[Explicit project results](project-workflow-compat.json)

## Scope and tool identity

The native CLI used Go 1.26.10, the existing v0.4.4-profile C++ frontend
and Clang 14. Koichiro 0.4.4 release revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3` had SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
added coverage reporting for all functions. Its local changes to loop
increments after `continue` were reviewed separately. The release binary
was used throughout. Both JSON records identify the driver, frontend and
native tools by digest.

## Mixed project

The [integration script](../../scripts/verify-project-workflow.py) builds a
temporary C++ shared library, a separately checked C++ bridge and Pomeranian
programs under a directory containing spaces. It generates a catalog from a
reviewed selection plan. The shared library reads a test environment value.

| Operation | Observation |
| --- | --- |
| Run without script approval | Refused before writing the hook marker |
| First run of `choices` | Two fresh translation-unit checks, output `42` |
| Repeat with identical inputs | Two checked object hits, output `42` |
| Change a bridge-only included header | Only the program object was reused, output `43` |
| Disable cache or select release optimization | No object hits |
| Filter to the configured case | Output `44` with its environment override |
| Run all cases | Outputs `44` and `43`, one conditional skip, one prebuild invocation |
| Select no tests | Nonzero status before prebuild |
| Build all examples | Two direct executions without a loader environment override, both printed `43` |
| Change a previously cached bridge to an unchecked index | Koichiro rejected the new input before compilation, previous output hash preserved |
| Clean | Cache-only cleanup preserved executables. Full cleanup preserved a manually edited file |

The unsupported index case runs only through the checker. The script never
executes a rejected program. The test shared library passed file-wide ownership,
bounds and initialization checks and had zero modeled memory functions.
The test uses a local shared library, with no dependency on SDL or Rust.

## Compatibility and memory checks

The [explicit project suite](../../scripts/verify-project.py) matched the
handwritten C++ outputs for quickstart, modules and native strings at O0
and O2. The `automaticDiscovery` field in that record refers to invocation
with an explicit source, which ignores an invalid local project. The suite
also verified command-line overrides and five configuration or output
rejections. The generated programs passed ASan with UBSan at O0 and O2.
Valgrind reported zero errors and zero bytes in use at exit for all six
explicit builds and the mixed project's editor executable.

A separate scalar bridge run linked two Koichiro-checked units at O2 with
standalone LSan. The program printed `43` and exited successfully with
`LSAN_OPTIONS=exitcode=23` outside the ptrace sandbox. The generated unit
verified 7/7 modeled functions. The bridge reported no modeled memory
functions. These results cover the tested programs and toolchain.

## Parallel build verification (2026-12-22)

The [parallel build test](../../scripts/verify-parallel-build.py) used Linux
x86-64, Go 1.26.10, Clang 14 and Koichiro v0.5.2 at revision
`e4a105bd9106d72494cb11da174cb71cbab6d902`. The checker executable had
SHA-256 `5cf9206c5e4ad9d32830bdc1521ca8cb6b341217536ae4be75cc6c35599f84c4`.
The local driver had SHA-256
`dcfec909ce319a9706c4cdbad64f3acb7c099348ea596aca187929600d7e82ca`.
The test records Clang invocations and makes the first two compilations
wait for each other. Preprocessor calls do not count as compilations.
This measures concurrency and reuse without assuming a timing threshold.

| Scenario | Observed result |
| --- | --- |
| Two simultaneous builds, separate outputs, same project | Three object compilations in total, three cache hits and two links in the original object order |
| Warm build with one job | Three hits, zero compilations |
| Compiler error after changing a private header | No link, prior executable unchanged, no pending object or active lock left |
| Retry after the error | One compilation and two hits |
| C++17 and C++20 groups, different macros and private headers, one shared source | Four objects including the generated entry. Both sets of compile-time assertions passed |
| Change only the first group's optimization | One compilation and three hits. Restoring its previous setting gave four hits |
| Two examples with two jobs | Compilations overlapped. Outputs were `42` and `17` |

The mixed project test was also repeated with this driver. Its changed
bridge failed Koichiro before compilation and the previous executable
was preserved. Valgrind reported zero errors and no outstanding allocations
for the tested editor executable.

## Reproduction

Use a current `pomec` with a sibling `pomeranian-frontend`. Set `driver`,
`bindings` and `KIR_KOICHIRO` to the respective tool paths.

```sh
python3 -B scripts/verify-parallel-build.py --driver "$driver" --koichiro "$KIR_KOICHIRO"
python3 -B scripts/verify-project-workflow.py --driver "$driver" \
  --koichiro "$KIR_KOICHIRO" --report build/workflow.json
python3 -B scripts/verify-project.py --driver "$driver" --bindings "$bindings" \
  --koichiro "$KIR_KOICHIRO" --report build/compatibility.json
go test ./internal/buildcli ./internal/projectconfig ./internal/projectcache \
  ./internal/nativebuild ./internal/nativerun ./tools/pomec
```
