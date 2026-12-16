# Pomeranian language implementation

## Scope and layers

This repository develops Pomeranian, a language related
to Kinmokusei. The user-facing command is `pomec`. KIR continues to mean the
intermediate representation and retains its own versioned serialization
contract independently of language branding. Existing module paths, internal
frontend command names and fixture extensions remain unchanged. Public source
files use `.pome`. See [C and C++ scalar names](native-type-names.md) for
the source type conventions and their native representations.

```text
Pomeranian source
  -> frontend: parse, resolve, type-check
  -> lowering: checked declarations to KIR
  -> KIR: validation and transformations
  -> C++ backend
  -> selected native toolchain
```

Kinmokusei itself is a separate language and is not being changed to remove Go
output. This project's new language has no Go-output compatibility requirement
or Go/C++ feature-selection annotations. C ABI publication, C++ imports,
programmer-selected memory management and OS/architecture cross-target
profiles remain design requirements. The [memory policy](memory-management.md)
covers manual ownership and release at the low level and Koichiro-checked
implementations of higher-level APIs.

## Existing implementation versus planned frontend

The implementation-language decision is now C++ for the new compiler body.
The first independent, deliberately limited frontend is implemented in
`frontend/cpp/`; see [C++ migration](cpp-compiler-migration.md) for its exact
scope and the remaining Go-backed stages. The bootstrap integration described
below remains available for comparison, not the long-term frontend architecture.

- `kir/` contains the intermediate representation, validation and emitters.
- `tools/pomec/` is the user-facing compiler driver; it connects an
  existing checked C++ frontend to KIR and C++ output. `tools/kir-source/` is a
  compatibility entry using the same source-generation implementation. The
  canonical `build` subcommand uses `internal/buildcli` and `internal/nativebuild`
  to verify generated C++ before invoking the selected native toolchain.
- `integration/kinmokusei/` currently lowers an external Kinmokusei checked AST.
  It is bootstrap/reference integration, not an independent new frontend.
- `integration/kinmokusei/cmd/kir/` is a provisional C++-only compiler entry
  point using that bootstrap integration. The command name is project branding,
  not a redefinition of the IR as a source language.
- The repository-owned frontend is being implemented. Its lexer/parser,
  AST, resolution, type checking and KIR lowering should be separate packages
  split further by syntax or feature. Backend packages must not import its AST.

The first frontend migration should preserve runnable vertical slices:
fixed-width scalar functions, calls, locals, arithmetic, branches and returns,
then modules, value types and function components. Each slice needs source
diagnostics and generated C++ execution tests before being counted as usable.
Existing checked-frontend tests provide regression assets, not an obligation to
replicate every Kinmokusei or Go feature. Reuse of frontend source must preserve
its licensing and attribution requirements.

## Provisional compiler entry

The bootstrap still requires a local Kinmokusei frontend checkout. It does not
download dependencies or modify either checkout's module files. From the root:

```sh
go run -buildvcs=false ./tools/kinmokusei-bridge \
  -frontend-root <path-to-frontend> -language -executable \
  integration/kinmokusei/testdata/scalar.km > program.cpp
clang++ -std=c++20 program.cpp -o program
./program
```

In language mode C++ is the default; `-backend kir` requests serialized IR for
inspection. `-library <namespace>` emits a public C++ library and `-header`
selects its header. Go output is rejected. The legacy development bridge remains
available for existing tests, not as a new-language output promise. Current
source spelling and `.km` filenames are bootstrap conventions, not a decision
about the new language's name or extension.

The internal provisional command accepts `-emit cpp`, `-emit ir`, or
`-emit header`; invalid modes and source errors emit no partial artifact. Its
hosted executable mode currently prints a zero-argument scalar entry's result,
not a general application runtime.

Renaming the project must not silently change KIR schema versions, external C
symbols, ownership contracts or program semantics. Existing module paths and
directories will be migrated explicitly rather than renamed as part of feature
work.

## Verification

The focused launcher tests and bootstrap `TestLanguage*` tests passed. They
check rejection of Go output and invalid option combinations, IR decoding,
C++ source/header emission, no partial output on source errors, and compilation
with Clang C++20 followed by execution yielding `42`. C ABI selection and
checked-metadata rejection tests also passed in this run. This is not a full
regression or evidence of an independent frontend. No memory-runtime changes
were made or new sanitizer results claimed for the CLI addition.
