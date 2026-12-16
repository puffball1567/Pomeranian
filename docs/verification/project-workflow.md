# Project workflow verification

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

## Reproduction

Use a current `pomec` with a sibling `pomeranian-frontend`. Set `driver`,
`bindings` and `KIR_KOICHIRO` to the respective tool paths.

```sh
python3 -B scripts/verify-project-workflow.py --driver "$driver" \
  --koichiro "$KIR_KOICHIRO" --report build/workflow.json
python3 -B scripts/verify-project.py --driver "$driver" --bindings "$bindings" \
  --koichiro "$KIR_KOICHIRO" --report build/compatibility.json
go test ./internal/buildcli ./internal/projectconfig ./internal/projectcache \
  ./internal/nativebuild ./internal/nativerun ./tools/pomec
```
