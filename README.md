# Pomeranian

Pomeranian is an experimental, statically typed language for writing native
C++ programs with TS-like syntax. It combines automatic memory management
with Koichiro checks built into the compiler workflow. You can use C++ libraries
through explicit contracts for ownership, borrowing and effects.

`pomec build` checks the generated C++ with Koichiro before native compilation.
A Red result stops the build. The default gate checks ownership, bounds and
initialization so problems such as supported use-after-release and out-of-bounds
accesses can be caught before execution. The compiler invokes a separately
installed Koichiro release.

The compiler command is **`pomec`**.
Use `pomec help` for commands and `pomec help <command>` for their options.
See the [project workflow](docs/workflow-commands.md) for project setup, tests,
formatting, C++ bindings, dependencies and native artifacts.

```ts
function sum(values: int64[4]): int64 {
  let total: int64 = 0;
  for (const value of values) {
    total += value;
  }
  return total;
}

function result(): int64 {
  return sum([3, 7, 11, 21]);
}
```

The executable example prints `42`. Source passes through an independent C++
frontend, KIR validation and C++20 generation, then a native compiler:

```text
Pomeranian source -> C++ frontend -> KIR -> C++20 -> native executable
```

The frontend is implemented in C++; the KIR validator and emitter currently
use Go. KIR is the intermediate representation, not the language name.

## Try v0.2.0

Install Go, Clang with C++20 support, and Koichiro v0.4.3. With `go`,
`clang++` and `koichiro` on PATH, run these commands from the repository root.
The documented environment is Linux x86_64 with libstdc++.
[Getting started](docs/getting-started.md) lists the verified versions.

Koichiro [v0.4.3](docs/verification/koichiro-v0.4.3.md) adds checks for
moved-from C++ classes. A known issue can reject a valid loop reassignment.
The [setup guide](docs/getting-started.md#select-a-fixed-koichiro-release)
shows how to keep the selected version independent of a development checkout.

**Upgrading from v0.1.2?** Build a fresh bundle in an unused directory and
regenerate saved KIR. See the [upgrade instructions](docs/release-v0.2.md#upgrading-from-v012).
For earlier releases, also check the [Koichiro migration guide](docs/koichiro-migration.md).

```sh
GOTOOLCHAIN=local go run -buildvcs=false \
  -ldflags=-X=go-to-nim/internal/buildinfo.Version=0.2.0 \
  ./tools/pomeranian-bootstrap
build/pomeranian/pomec doctor
build/pomeranian/pomec run examples/quickstart/main.pome
```

The example prints `42`. If Koichiro is outside PATH, add
`-koichiro /path/to/koichiro` to the bootstrap command. The bundle remembers the
Koichiro and Clang paths selected during setup.

`run` forwards standard streams and program arguments, preserves the program's
exit status and removes its temporary binary. See
[running programs](docs/running-programs.md) for execution deadlines and `--`
argument separation.

Build settings can be shared through an explicitly selected
[project file](docs/project-files.md):

```sh
build/pomeranian/pomec run -project examples/projects/quickstart/pomec.json
```

The [compiler command guide](docs/compiler-commands.md) also covers `check`
without linking/execution and `emit` for atomic C++/KIR/header output.
`pomec package` builds a checked static C++ library and installs a CMake
target. See [library packages](docs/library-packages.md) for optional vcpkg
dependencies.
Use [source packages](docs/source-packages.md) to install versioned
Pomeranian dependencies, restore their lock and import them by name.

The builder checks all frontend translation units with Koichiro before native
compilation and produces both public CLIs plus their matching frontend.
The driver finds that sibling frontend automatically. A successful
`pomec build` links the hosted executable and replaces the requested output
atomically. The source-generation interface also supports custom native
workflows. See the
[native build guide](docs/native-build.md) for options and initial host limits.

The current experimental source release is **0.2.0**. See the
[v0.2 release scope](docs/release-v0.2.md) for supported platforms and language features.

## Usable scope

- Typed functions, defaults, recursion, branches, loops and switches.
- Scalar values, strings, records, classes, fixed/dynamic arrays and maps.
- Checked concrete generics, callbacks and multiple source files.
- Automatic owning values, inferred borrows and supported shared/weak storage.
- Explicit C++ imports, selected native classes/templates, native values,
  copied reference results and selected C ABI exports.
- Scalar atomics and fixed-address device registers. [Device registers](docs/cpp-mmio.md)
- High-level tagged scalar unions with checked member access.
  [Tagged unions](docs/cpp-tagged-unions.md)
- Local native scalar unions with named members and direct C++ layout.
  [Native unions](docs/cpp-native-unions.md)
- Local scalar `CppRef<T>`, `CppRRef<T>` and fixed `CppPtr<T>` bindings.
  [References and pointers](docs/cpp-local-aliases.md)
- [Single inheritance](docs/cpp-class-inheritance.md) with `extends`, `virtual`,
  `override` and local read-only base references.
- [Scoped destructors](docs/cpp-class-destructors.md) for local classes with
  scalar fields.

Each family retains limits on types, signatures and composition. General C++
inheritance, pointer arithmetic, reference returns and unrestricted
header/template discovery are not implemented. This is not TypeScript, npm or
whole-C++ compatibility. New source files use `.pome`. Existing `.kirsrc`
files and imports remain supported.

The [source capability checklist](docs/cpp-source-progress.md) and
[C++/Pomeranian correspondence](docs/cpp-pomeranian-correspondence.md) record
accepted scopes and test evidence. Their counts are selected work inventories,
not overall completion percentages or standard-library coverage.
The [low-level parity audit](docs/cpp-parity-audit.md) records comparisons
with handwritten C++, upstream test references and confirmed differences.

## C++ libraries and memory

`pomeranian-bindings` discovers explicitly selected declarations with Clang.
It generates an import catalog; arbitrary headers do not automatically become
safe source APIs. Reviewed lifetime/ownership/effect contracts remain necessary.
See the [native string-array example](docs/cpp-native-string-arrays.md) and
[header discovery](docs/cpp-header-discovery.md).

Ordinary source code uses automatic cleanup. The compiler validates supported
ownership and borrowing rules, and generates C++ values, moves and RAII.
Read the [memory policy](docs/memory-management.md) and
[Koichiro integration boundaries](docs/koichiro-configured-safety.md) for the precise
scope. Verification includes handwritten C++ comparisons, ASan, UBSan, LSan
and Valgrind. See the [verification index](docs/koichiro-compiler-verification.md).

## License

Pomeranian is available under [Apache-2.0](LICENSE). The
[generated-output permission](docs/generated-output-permission.md) covers
Pomeranian code automatically included in your generated sources, headers,
libraries and executables. You may distribute those artifacts under terms of
your choice.

[Third-party notices](THIRD_PARTY_NOTICES.md) list upstream licenses for
Koichiro, the toolchain and package tools.

## Development

[Contributing](CONTRIBUTING.md) describes the package structure and grouped
checks. The [source-candidate guide](docs/source-distribution.md) describes
local, checksummed archives tied to a matching build and completed smoke matrix.

The [retained development notes](docs/legacy-development.md) describe earlier
Go-to-Nim and Kinmokusei bridge assets. Those paths remain available for
engineering work and are not Pomeranian output commitments. Existing Go module
paths and KIR serialization identities stay unchanged. Previous `pomeranian`,
`hakuryu`, `hakuryu-bindings` and `kir-source` commands remain compatibility
entrypoints.
