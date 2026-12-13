# Pomeranian v0.1 scope and readiness

Release series: **0.1**, experimental. The final patch was v0.1.2. Development builds in this series report **0.1.0-dev**.

## Initial distribution profile

The first documented profile is a source-built **Linux x86_64** compiler bundle
using Clang/C++20 and libstdc++. It includes the two public CLIs and matching
frontend. Go bootstraps the driver, KIR validator and emitter. Koichiro is selected
explicitly as an external checker; neither Koichiro nor the native toolchain is
bundled. Go/Nim development backends are retained assets, not product outputs.

The [native build command](native-build.md) combines checked generation,
compilation and linking for hosted executables in this profile.
The [`run` command](running-programs.md) executes a temporary checked build and
removes it after completion.
Windows/macOS binaries, cross-compilation packages and automatic package-manager
installation are not claimed by v0.1.
They remain possible future work. Do not mark those systems supported solely
because generated source is C++20.

## Language boundary

The release exposes the implemented source profiles in the
[source checklist](cpp-source-progress.md) and
[native correspondence](cpp-pomeranian-correspondence.md). Typed control flow,
functions, classes, generics, collections, automatic owners, source modules and
selected C++ imports have usable subsets. Each retains its documented limits.

The v0.1.2 inventory had **6 supported / 27 partial / 4 pending**
low-level rows, with **33/37** admitting a usable source slice. All 19
high-level rows were partial. See the
[archived correspondence table](https://github.com/puffball1567/pomeranian/blob/v0.1.2/docs/cpp-pomeranian-correspondence.md).
The [v0.2.0 release](release-v0.2.md) adds initial support for the four
remaining low-level families.

## Compatibility and safety policy

Before 1.0, syntax, source extensions, CLI flags and managed/native
API profiles may change. Record user-visible changes in the changelog rather
than implying stable C++ or TypeScript compatibility. Version queries identify
the compiler distribution; KIR has a separate serialized version contract.
Unsupported forms must produce diagnostics rather than silently changing the
program's logic. JavaScript coercion, npm/Node compatibility and a Go-output
backend are outside the product contract.

Ordinary source memory management is automatic. Low-level reach does not grant
permission to bypass required verification. Koichiro runs before native frontend
compilation. `pomec build` checks generated programs before native compilation;
source-only output receives file-wide opt-in markers and requires a separate
check before manual native compilation/execution. External noescape and
until-copy promises are reviewed assumptions, not general lifetime proofs.
Runtime memory tests and independent result comparisons complement static
checking. No hard-real-time, freestanding-library or arbitrary-library safety
claim is made for the initial hosted profile.

## Preparation status

- [x] [Verified `pomec` command](verification/pomec-command.md) and `pomeranian-bindings` identity.
- [x] Development-version queries independent of native tool availability.
- [x] Shared mandatory Koichiro gate for source bootstrap and frontend tests.
- [x] Staged source build with matching binaries and relative-path fingerprints.
- [x] Getting-started examples, documented pipeline and support boundaries.
- [x] [Checked hosted `pomec build`](verification/native-build.md), with preserved output on verification/compiler failure.
- [x] [Temporary checked `pomec run`](verification/run-command.md), with standard streams, arguments and program exit status.
- [x] [Verified explicit project settings](verification/project-settings.md) shared by build/run, with strict version/field validation.
- [x] [Verified compiler commands](verification/compiler-commands.md): check, emit, command help and version.
- [x] [Verified workflow and C++ reference](verification/workflow-and-cpp-reference.md), including object/assembly output and source annotations.
- [x] Fast Go CI definition with pinned action revisions and read-only permissions.
- [x] [Completed bootstrap/example verification](verification/v0.1-bootstrap.md) for the recorded inputs.
- [x] [Verified local source candidate](verification/source-candidate.md) with matching source, build and smoke identities.
- [x] [Apache-2.0 license](../LICENSE) and [permission for generated output](generated-output-permission.md).
- [x] [Verified current 0.1.0 candidate](verification/v0.1.0-candidate.md), including native smoke tests and public compiler commands.
- [x] [Verified Koichiro v0.4.0 source revision](verification/koichiro-v0.4.0.md) with documented build prerequisites.
- [x] [Pomeranian's public repository](https://github.com/puffball1567/pomeranian) and project overview.

The [hosted Go workflow](https://github.com/puffball1567/pomeranian/actions/workflows/go-checks.yml)
checks build orchestration, declaration parsing, reports and fail-closed build
tests. The local native pipeline checks the full C++ frontend and exercises
generated programs with sanitizers and Valgrind.

Pomeranian uses [Apache-2.0](../LICENSE). The
[generated-output permission](generated-output-permission.md) covers generated
C++ sources, headers, libraries and executables. Koichiro is a separate
dependency with its own license.

Use [getting started](getting-started.md) and
[contributing](../CONTRIBUTING.md) to reproduce the source workflow.
The [source-candidate tool](source-distribution.md) ties local archives to
their checked build and smoke report. The
[v0.1.0 release](https://github.com/puffball1567/pomeranian/releases/tag/v0.1.0)
provides the initial source and verification reports.
[v0.1.1](https://github.com/puffball1567/pomeranian/releases/tag/v0.1.1) adds
[`.pome` as the default source extension](verification/pome-source-extension.md).

[v0.1.2](https://github.com/puffball1567/pomeranian/releases/tag/v0.1.2)
uses Koichiro v0.4.0 and KIR v2. See the [migration guide](koichiro-migration.md).
