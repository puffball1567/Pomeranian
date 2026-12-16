# Pomeranian v0.3.0

This experimental source release targets Linux x86-64. The verified profile
uses Go 1.26.10, Clang 14 with C++20 and libstdc++, and a separate installation
of Koichiro v0.4.4. A Red finding stops native compilation.

## Upgrading from v0.2.0

1. Before upgrading, rename declarations and import aliases that use one of
   the eleven new [reserved scalar names](native-type-names.md). These are
   `bool`, `float`, `double` and the signed and unsigned fixed-width names
   from `int8_t` through `uint64_t`. Earlier type spellings still work.
   For example, rename a function called `double` to `twice` and update its
   callers. The expression `double(x)` now means a numeric conversion.
2. Install [Koichiro v0.4.4](https://github.com/puffball1567/koichiro/releases/tag/v0.4.4).
   Update explicit tool paths in your project as needed. This version
   recognizes reassignment of moved-from class instances inside loops.
3. From the v0.3.0 source root, build a fresh bundle in an unused directory.
   Regenerate saved KIR and C++ output from source.

```sh
GOTOOLCHAIN=local go run -buildvcs=false \
  -ldflags=-X=go-to-nim/internal/buildinfo.Version=0.3.0 \
  ./tools/pomeranian-bootstrap -jobs 6 -out build/pomeranian-v0.3.0
export PATH="$PWD/build/pomeranian-v0.3.0:$PATH"
pomec version
pomec doctor
pomec run examples/quickstart/main.pome
```

The example prints `42`. Reduce `-jobs` on memory-constrained hosts or omit
it for serial compilation. If Koichiro is outside PATH, add
`-koichiro /path/to/koichiro` to the bootstrap command. Omitting the
linker flag selects the development version `0.3.0-dev`.

## Run a project

The [bridge example](../examples/projects/bridge/pomec.json) includes two
executables, a C++ helper, a binding plan and a test. From the source root
with the new bundle on PATH, run the following commands.

```sh
cd examples/projects/bridge
pomec run --example choices
pomec build --all-examples --release
pomec test --filter choices
pomec clean
```

- Project commands without an explicit source look for `pomec.json` in the
  current directory only. An explicit source skips discovery. Use `-project`
  to select a specific file or approve a project that selects custom tools.
- Use `runtimeLibraryDirs` for child processes and `rpath` for a Linux
  executable with embedded search paths. The latter records absolute paths.
- Set `cache` to `true` or pass `--cache` to reuse checked objects locally.
  The compiler checks input fingerprints and relinks each build. Use
  `--no-cache` for fresh verification and `pomec clean --cache` to discard
  this project's cached objects.
- The driver checks generated C++ and declared C++ bridge sources.
  External tools such as Cargo can run via reviewed prebuild commands
  with `--allow-scripts`. Prebuilt libraries and code compiled by external
  commands fall outside the driver's verification scope.

See [project workflows](project-workflows.md) for settings, test selection
and cache invalidation.

## Language and native behavior

- [Integer comparisons](verification/llvm-integer-parity.md) handle mixed
  signedness. Use `fitsInteger<T>(x)` before narrowing.
- [References and pointers](cpp-local-aliases.md) support private parameters,
  selected temporaries, native struct fields, fixed arrays and inline C
  arrays. A pointer to a single object permits only the index `[0]`.
- [Explicit scalar allocation](cpp-local-aliases.md#explicit-scalar-allocation)
  uses `new T(value)` and `delete p`. A borrowed pointer cannot be deleted.
  General pointer arithmetic and array allocation remain outside this profile.
- [Boxed arrays](cpp-owned-arrays.md#reading-with-a-default) support fallback
  reads. For a nonempty array, `atOr(-1, d)` reads the last element and
  `readOr(-1, d)` returns the default. Both evaluate the default once.

See the [changelog](../CHANGELOG.md), [C++ correspondence table](cpp-pomeranian-correspondence.md)
and [performance measurements](verification/scalar-owner-access.md).
The table tracks selected goals. The measurements apply to the listed
programs and toolchains.

## Verification and distribution

The GitHub prerelease provides source and verification reports. Build the
tools locally using the [setup guide](getting-started.md). See the
[checker identity and limits](verification/koichiro-v0.4.4.md),
[project checks](verification/project-workflow.md) and
[generated output terms](generated-output-permission.md).

The release build used Koichiro commit
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, binary SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
Ownership, bounds and initialization checks covered all 252 frontend
translation units before native compilation. Koichiro reported 105
memory functions, 26 verified and zero Red. The verified count describes
the checker's coverage. A successful build leaves some paths unverified.
