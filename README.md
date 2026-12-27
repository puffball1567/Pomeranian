# Pomeranian

Pomeranian is an experimental, statically typed language for writing native
C++ programs with TS-like syntax. You choose how to manage memory.
Low-level code can transfer ownership and choose when to release a Box. Higher-level
APIs can handle those decisions internally, including scope-based cleanup for
`Box<T>` and `Array<T>`. See the [memory policy and current limits](docs/memory-management.md)
for the supported operations and Koichiro checks. You can use C++ libraries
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
Pomeranian source -> C++ frontend -> KIR -> C++20 -> Koichiro -> native executable
```

The frontend is implemented in C++; the KIR validator and emitter currently
use Go. KIR is the intermediate representation, not the language name.

## Install pomec

On Linux x86-64 with Go, Git, Clang, libstdc++ and libclang installed,
install the `pomec` launcher through Go, then use it to fetch the published
sources and set up the checked compiler and Koichiro for the current user.

```sh
go install github.com/puffball1567/pomeranian/tools/pomec@latest
go_bin=$(go env GOBIN)
if [ -z "$go_bin" ]; then
  go_path=$(go env GOPATH)
  go_bin="${go_path%%:*}/bin"
fi
"$go_bin/pomec" self install
export PATH="$HOME/.local/bin:$PATH"
pomec doctor
```

Go-based installation requires a release that declares the GitHub Go module
path. For v0.3.1, use `scripts/install.sh` from that release's checkout.
For one-command setup with `go run`, or if Go and Pomeranian use the same
binary directory, see [compiler installation and switching](docs/compiler-installation.md).

To install from a trusted Git checkout at a release tag, run these commands
from its root.

```sh
sh scripts/install.sh
export PATH="$HOME/.local/bin:$PATH"
pomec doctor
pomec run examples/quickstart/main.pome
pomec versions
```

Use `pomec versions --remote` to list releases and `pomec use X.Y.Z` to select
one by number. This also works for releases marked as prereleases. Add
`--offline` before the version to select an already installed compiler.
Preview removal with `pomec self uninstall --dry-run` and run
`pomec self uninstall` to confirm.

## Build a standalone bundle

Install Go, Clang with C++20 support, and Koichiro v0.6.0. With `go`,
`clang++` and `koichiro` on PATH, run these commands from the repository root.
The documented environment is Linux x86_64 with libstdc++.
[Getting started](docs/getting-started.md) lists the verified versions.

Koichiro [v0.6.0](docs/verification/koichiro-v0.6.0.md) uses a separate
`koichiro-c` executable to read C and C++ and applies ownership contracts
across source files checked together.
The [setup guide](docs/getting-started.md#select-a-fixed-koichiro-release)
shows how to keep the selected version independent of a development checkout.

**Upgrading from v0.2.0?** Rename identifiers that conflict with the 11 new
[scalar names](docs/native-type-names.md), including `double`. Review the
[upgrade instructions](docs/release-v0.3.md#upgrading-from-v020) before rebuilding.
For earlier releases, also check the [Koichiro migration guide](docs/koichiro-migration.md).

```sh
GOTOOLCHAIN=local go run -buildvcs=false ./tools/pomeranian-bootstrap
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

With no source argument, `pomec` finds `pomec.json` in the current directory.
See [project workflows](docs/project-workflows.md) for C++ bridge builds,
checked object caching and test discovery. Use `-project` to select a
[project file](docs/project-files.md) explicitly.

```sh
build/pomeranian/pomec run -project examples/projects/quickstart/pomec.json
build/pomeranian/pomec run -project examples/projects/bridge/pomec.json --example choices
```

The [compiler command guide](docs/compiler-commands.md) also covers `check`
without linking/execution and `emit` for atomic C++/KIR/header output.
`pomec package` installs a checked static library with a C++ header and,
for `export c` functions, a C header. Use `pomec package --c-shared` to
publish a shared library with only the selected C symbols. See
[library packages](docs/library-packages.md) for a C11 client and vcpkg dependencies.
Use [source packages](docs/source-packages.md) to install versioned
Pomeranian dependencies, restore their lock and import them by name.

The builder checks all frontend translation units with Koichiro before native
compilation and produces both public CLIs plus their matching frontend.
The driver finds that sibling frontend automatically. A successful
`pomec build` links the hosted executable and replaces the requested output
atomically. The source-generation interface also supports custom native
workflows. See the
[native build guide](docs/native-build.md) for options and initial host limits.

See the [published releases](https://github.com/puffball1567/Pomeranian/releases)
for available versions and the [changelog](CHANGELOG.md) for changes between
versions. When upgrading, keep `pomec` and `pomeranian-frontend` from the same
release and regenerate saved KIR from source.

## Usable scope

- Typed functions, defaults, recursion, branches, loops and switches.
- Scalar values, strings, records, classes, fixed/dynamic arrays and maps.
- [Checked integer parsing](docs/cpp-strings.md#integer-conversion-and-radix)
  with `parseInteger<T>(text, base)` for user input and text formats.
- Checked concrete generics, callbacks and multiple source files.
- Automatic owning values, inferred borrows and supported shared/weak storage.
- [C library imports](docs/c-imports.md) with owned handles and Koichiro contracts.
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

The [feature progress dashboard](docs/cpp-feature-milestones.md) shows
completed and open items within each family, changes since the first snapshot
and the tests behind each completed item.
The [source capability checklist](docs/cpp-source-progress.md) and
[C++/Pomeranian correspondence](docs/cpp-pomeranian-correspondence.md) record
accepted scopes and test evidence. Their counts are selected work inventories,
not overall completion percentages or standard-library coverage.
The [low-level parity audit](docs/cpp-parity-audit.md) records comparisons
with handwritten C++, upstream test references and confirmed differences.
The [performance measurements](docs/verification/performance.md) compare
generated code with handwritten C++ across integer, array, reference, text
and ownership workloads. See the [measurement policy](docs/api-performance.md)
for the conditions used to evaluate API costs.

## C++ libraries and memory

`pomeranian-bindings` discovers explicitly selected declarations with Clang.
It generates an import catalog; arbitrary headers do not automatically become
safe source APIs. Reviewed lifetime/ownership/effect contracts remain necessary.
See the [native string-array example](docs/cpp-native-string-arrays.md) and
[header discovery](docs/cpp-header-discovery.md).

Memory management is a design choice. The [Box example](examples/memory-policy/main.pome)
chooses an explicit release point with a consuming function. Its high-level
`sumPair` API keeps that responsibility inside the implementation.
The compiler checks ownership and borrowing, then emits C++ values, moves,
references and scope guards. Arbitrary raw allocation and deletion are still
outside the supported source subset.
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
