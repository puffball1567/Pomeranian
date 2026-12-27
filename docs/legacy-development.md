# Retained compiler development notes

These notes preserve earlier Go/Nim and Kinmokusei integration work. They are
not the current Pomeranian release contract. Start with the
[current README](../README.md) and [getting started](getting-started.md).

Pomeranian is a language under development, related to
Kinmokusei, with TS-like syntax, KIR as its intermediate representation and C++
as its output. Its user-facing command is `pomec`. KIR remains an IR, not the
source-language name. Go output and the
Go/C++-specific generic/template annotation split are no longer planned product
features. Existing dual-output code, examples and measurements below describe
retained implementation assets, not the future language compatibility contract.
See the [current output and ABI policy](pomeranian-target-policy.md).
The [language implementation plan](language-implementation.md) separates
the new frontend from existing IR/backend and bootstrap integration assets.
The [C++ compiler migration](cpp-compiler-migration.md) now includes an
independent scalar source frontend; KIR validation and C++ emission still use
the retained Go implementation during this first migration slice.
The [Pomeranian source generation command](cpp-source-driver.md) connects a
checked C++ frontend executable to validated KIR, executable C++ and native C++
library/header output without using the Kinmokusei bridge.
The independent frontend's [implementation checklist](cpp-source-progress.md)
tracks usable scope, remaining work and test evidence separately from backend
assets. Run `go run -buildvcs=false ./tools/coverage-report -cpp-source-only`
(optionally `-format=json`) to reproduce its counts.

The current Pomeranian pipeline is:

```text
Pomeranian source -> C++ frontend -> KIR -> C++20 -> native toolchain
```

The frontend is implemented in C++; KIR validation and C++ generation remain
Go-backed during migration. The command currently generates source artifacts,
not a combined native compile/link step. Build its user-facing entry with:

```sh
go build -buildvcs=false -o build/pomeranian ./tools/pomeranian
```

The previous `tools/hakuryu`, `tools/hakuryu-bindings` and `tools/kir-source`
entries remain available for compatibility. New development uses `pomeranian`
and `pomeranian-bindings`. Dated verification records retain their original
command names and source hashes. The
internal frontend executable, Go module path, source fixture extensions and KIR
serialization identity are unchanged by this naming update.
The previous report URL remains a compatibility link to the
[current C++/Pomeranian correspondence](cpp-pomeranian-correspondence.md).
Catalog version 4 keeps its existing JSON keys and acceptance-goal fingerprint;
internal standard-module and Clang-probe identities remain stable.

## Retained development paths

This repository originated as a Go-to-Nim source-to-source compiler exploring
a native backend for OnsenTamago. The following assets remain available for
development and comparison; they are not Pomeranian output commitments.

The retained backend paths are:

```text
checked Go source -> Nim source -> native artifact
checked Kinmokusei semantics -> KIR -> Go or C++20
```

The initial direct `.km` source connection is available through the separate
[development frontend bridge](kinmokusei-frontend-bridge.md). It uses the
existing parser/type checker and lowers its checked AST directly to KIR, with
a deliberately narrow fixed-width value/control-flow profile. It is not yet integrated
into Kinmokusei's standard CLI or a whole-language C++ backend.

Capture-free const arrows with named value-record props can be composed and
executed on both outputs with
the bridge's `-executable` option. See the runnable
[function-component groundwork](function-components.md) example; JSX,
captured callbacks and UI rendering remain unconnected.
The [array-props example](value-paths.md) also updates mixed record/array
paths while preserving the caller's original value props.
The [callback example](function-values.md) passes a component as a typed
function value; C++ uses allocation-free capture-free function pointers.
The [callback-props example](callback-storage.md) stores those callbacks
in value props and fixed arrays, including copying and replacement.
The [optional-callback example](optional-callbacks.md) adds null guards,
installation and clearing without a managed callable box.
The [generic-props example](generic-functions.md) reuses one typed mapper
for component props through concrete specialization on both outputs.

This is not a general-public compatibility claim. The work starts with a
defined Go profile, target-specific runtime adapters, and differential tests
against observable Go behavior. Hosted Nim targets use ARC and the KoutenDB
ownership model: acyclic strong ownership, explicit foreign-resource lifetime,
and stable weak IDs for non-owning graph edges. The separate freestanding core
uses no memory manager or managed references.

The compatibility contract is semantic, not an obligation to reproduce the Go
runtime internally. Faster or more predictable allocation, scheduling, data
layout, whole-program optimization, and direct native emission are encouraged
when independently handwritten Go and the generated artifact retain identical
specified results, including numeric and failure behavior. Unsupported target
semantics fail closed rather than being approximated.

ARC is a determinism and portability contract, not only a build option. ORC's
adaptive cycle collector makes collection timing, traversal work, destruction,
and peak retained memory depend on runtime history, so ORC is unsupported for
the strict embedded and hard-real-time target contract. Hosted generated
artifacts use ARC and reject strong cycles before emission. The complete policy and
native-safety matrix are in
[docs/memory-management.md](memory-management.md). Current reproducible
results are recorded in
[docs/verification-results.md](verification-results.md).
AST-statement coverage for the handwritten Go differential workloads and the
Go implementation, plus fixture evidence for the fixed accepted-feature
catalog, is recorded separately in
[docs/go-coverage.md](go-coverage.md); it deliberately does not claim a
percentage of the entire Go language.
Overall Go 1.23 syntax breadth is tracked with supported, partial, and
unsupported counts in
[docs/go-syntax-progress.md](go-syntax-progress.md).
KIR Go and C++ output have separate versioned planned-capability checklists in
[docs/backend-progress.md](backend-progress.md). Each row records the
goal, backend status, direct frontend connection, remaining work and named
test evidence. `go run -buildvcs=false ./tools/coverage-report -progress-only`
prints the checklist without running coverage workloads; `-format=json`
provides the same records for automation. These rates do not measure whole
Go/C++ syntax or remaining engineering effort.
For the retained Go compatibility path, the alignment denominator is
OnsenTamago's 82 Go-compatibility contracts; synchronization and current gaps
are recorded in
[docs/onsentamago-alignment.md](onsentamago-alignment.md).
The machine-readable report and canonical verification CLI use product-neutral
`upstreamCompatibility`, `-upstream-root`, and `-upstream-label` names. The
current product name is display metadata, so a future rename does not change
compiler profiles, fixture identities, or the report schema.
The minimum Go toolchain is 1.23, and the Linux AMD64 compatibility matrix also
executes the complete suite with Go 1.26 and Go 1.27. Module semantics from
1.23 through 1.27 are propagated into type checking and generated artifacts.
The planned fixed-capacity and bounded-work build contract is described in
[docs/embedded-target-profile.md](embedded-target-profile.md).
The runtime-free driver, kernel, and firmware direction is specified in
[docs/low-level-backend.md](low-level-backend.md). Target-profile version
3 makes hosted ARC versus freestanding dependencies explicit. Its first
freestanding phase emits a standalone, memory-manager-free C object for an
audited fixed-width scalar, fixed-array, and value-struct core; unsupported
runtime-dependent source fails closed and never falls back to ARC.
Each accepted build also emits a product-neutral versioned freestanding ABI
manifest and C header. They bind the external symbol, calling convention,
target-profile digest, and exact Go/Nim/C fixed-width result representation.
F2a also emits a product-neutral, digest-bound typed-IR snapshot for the
accepted freestanding types, function signatures, operations, and executable
scalar statements. F2b adds a first `direct-c` backend for bool and
signed/unsigned fixed-width functions consisting of one return expression or
local declarations, assignments, nested `if`/`else`, and a final return. It consumes the serialized IR, does not invoke Nim,
supports boolean logic, signed/unsigned comparisons, and Go-equivalent signed
wrapping arithmetic. Fixed-width division and remainder preserve Go's signed
minimum-value behavior and use a deterministic freestanding trap for a zero
divisor. Fixed-width shifts preserve signed arithmetic-right-shift and
wide-count behavior, with a deterministic trap for negative counts.
`if` initializers, branch-local returns, loops, switches, and
parallel assignments still fail closed. The current Nim emitter remains
AST-driven; broader IR-driven control flow remains a later low-level gate.
Source `else if` chains normalize to nested conditionals; Direct C accepts
them only within its existing single-final-return rules.
The first versioned Kinmokusei IR is now implemented under `kir`. The checked
freestanding scalar path lowers into KIR, records its digest, and can emit both
portable Go and runtime-free C++20 without reading the source AST. Portable
`any` templates become Go generics or native C++ templates; the compiler-known
`kir.cpp.move` operation uses an identity fallback in Go and `std::move` in
C++. `BackendDirectCPP` emits `generated.cpp`, preserves the C ABI entry with
`extern "C"`, and produces a relocatable object with no Go or Nim runtime.
KIR parameter ownership is inferred and serialized by the compiler: ordinary
fixed-width values remain values, read-only generic/managed parameters become
C++ `const T&`, mutable borrows become `T&`, and proven transfers become
callee-owned values with move-only call sites. Generated C++ relies on RAII;
Kinmokusei users do not write `free` or manage release keys. The validator
rejects borrowed-value consumption, use after consume, mutable-borrow
temporaries, and conflicting aliases before C++ emission.
The KIR API also supports hosted move-only scalar owners with automatic
borrowing, transfer, replacement, and cleanup. They require explicit hosted
memory metadata; the checked-Go adapter and production freestanding profile
remain scalar-only. The separate direct Kinmokusei bridge also connects
recursive fixed arrays with scalar leaves to Go/C++, including checked nested
writes, integer updates, value parameters/results and snapshot range.
Constructed KIR can call explicitly trusted nonthrowing C++ functions using
scalar or `std::array` values; source `import cpp`, foreign owners and Go
foreign C ABI adapters remain unconnected.
The schema, validation rules, and current boundary are documented in
[docs/kir.md](kir.md).
The narrower accepted shapes and source/backend connections are listed in
[docs/kir-support-matrix.md](kir-support-matrix.md). KIR branch returns now
include early exits and nested all-returning conditionals, including normalized
source `else if` chains; this does not imply
complete Go function or control-flow support.
Its E1 schema/reporting and E2 fixed-capacity byte-slice/bounded-map backing
stores are implemented. E3 now also fixes WeakID/export-handle metadata slots
and routes strict native ARC allocations through a profile-sized fixed byte
arena with a one-way post-initialization freeze and runtime high-water
counters. Target-profile versions 2 and 3 also reject a linked hosted artifact whose full
ELF writable-load footprint exceeds `maxStaticBytes`. Stack-bound enforcement
remains in progress. E4 now proves canonical local loop bounds, rejects
strict-target recursion, expands direct-call costs across same-module imports,
charges fixed-container, fixed-arena, ownership-copy, WeakID, and public C ABI
adapter worst cases, and records local, entry, and ABI operation bounds. The
longest acyclic owned-reference destruction chain is also checked
against `maxOwnershipDepth`. Strict native builds now reject known compiled
call paths—including public C ABI adapters—above `maxStackBytes` using
compiler-produced stack/call-graph data. Foreign-body contracts, external
runtime stack contracts, and target WCET evidence remain open; uncontracted
foreign calls fail closed in strict builds instead of receiving a zero bound.

When the supported profile, ownership rules, and verification gates are proven,
the implementation should move into OnsenTamago as an internal backend rather
than remain a separately distributed tool.

Implementation scope and acceptance gates are defined in
[docs/implementation-scope.md](implementation-scope.md).

The private P0 compiler is implemented under `internal/compiler`. Its precise
source mapping is recorded in [docs/p0-mapping.md](p0-mapping.md). The test
suite type-checks rejection fixtures and differentially executes handwritten Go
and generated Nim against independent fixture oracles:

```sh
KIR_KOICHIRO=<path-to-koichiro-executable> go test ./...
```

The C++ frontend tests require the explicitly selected koichiro checker to pass
file-wide ownership, bounds and initialisation checks before any C++ compilation
or execution; see
[compiler verification](koichiro-compiler-verification.md).

P1 ownership-manifest validation, named-struct pointer lowering, policy-checked
`[]byte` buffers with composite literals, two/three-index slicing, overlap-safe built-in `copy`, and byte-element/slice-spread/raw-string-spread `append`, bounded maps with scalar or fixed-array keys, scalar value-copy and opaque-handle C ABI
exports, and the Nim `WeakID`/opaque-handle runtime are described in
[docs/p1-ownership.md](p1-ownership.md). General slices, richer map
operations, explicit error values, and broader pointer-parameter ABI adapters
remain under development.
