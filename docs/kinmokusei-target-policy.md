# Language output and KIR ABI policy

This document defines the new sibling language's output, KIR C/C++ interop and
toolchain policy. It is a design contract, not a claim that every listed
feature is already implemented.

## Output direction

KIR remains the intermediate representation, not the source language. Pomeranian,
a language related to Kinmokusei, is being developed in this repository and
uses KIR. Its user-facing command is `pomec`.
These decisions do not change Kinmokusei itself.

C++ is the new language's production output target. Go output is no longer a
planned product feature, and Go compatibility must not constrain the new
language's syntax, types or semantics. Earlier dual-output plans for this
project are superseded by this policy.

Existing Go emission, Go-to-Nim conversion and their tests remain implementation
assets pending a separate retirement or reuse change; their presence is not a
commitment to support future source-language features. Independently handwritten Go
may remain a differential oracle for operations with matching specified
semantics, not a definition of the entire language. The KIR -> Go -> Nim -> C
route is no longer a required full-language output path.

## C++ language foundation

The language is a statically typed, TypeScript-like way to express C++, not a
JavaScript runtime or a TypeScript compatibility implementation. Its low-level
surface should preserve C++ distinctions where they affect behavior: values,
references, pointers, constness, copy/move operations, layout and template
instantiation. Syntax may differ; unavailable distinctions must not silently
collapse into different semantics. Existing defined integer operations retain
their documented behavior until an explicit language-design change.

Direct `import cpp` integration is the foundation. Higher-level APIs add ergonomic
automatic resource management without becoming a mandatory wrapper around every
C++ capability. Such APIs may have measurable costs; the low-level surface must
remain available for tuning and constrained systems. This is a design direction,
not a claim of complete C++ source or library coverage today.

The normal build lowers source to KIR and C++, then compiles and links it with
the existing C++ library implementation. Optional C++-to-language migration is
a separate future tool, not a required round trip during each build. Equivalent
representations alone do not establish a complete C++ source translator.

Pomeranian lets the programmer choose memory management, including manual
allocation and release. High-level APIs can encapsulate those operations.
Koichiro verification applies to both layers and their call boundaries.
See the [memory policy](memory-management.md) for current implementation limits.
Generic annotations describe contracts; external configuration
can supply library or target-specific specifications. Unsupported checks and
trusted assumptions must remain visible. Hardware protocols and timing guarantees
require corresponding models and evidence, not merely configuration declarations.
Koichiro currently checks generated C++ translation units. General source
regions for manual memory operations remain open.

## Responsibility split

This repository will contain the new language frontend, KIR and C++ backend as
separate layers. The frontend owns parsing and checking; lowering produces
validated KIR consumed by the C++ backend. The existing Kinmokusei integration
currently reuses an external checked frontend and is a bootstrap asset, not
the completed new language frontend. Frontend/backend integration covers
`import cpp`, koichiro contracts, ABI classification, target profiles and
cross-target diagnostics.

## Language features

The proposed Go-generics versus C++-templates annotation split is withdrawn,
including `@go_generics`, `@cpp_template`, their spaced spellings and language
target blocks introduced for dual output. Generic/template features should
have ordinary source-language semantics without a Go-compatible fallback obligation.
This decision does not claim that arbitrary C++ templates are already supported
or define a replacement source syntax.

Memory safety, ownership and foreign-library contracts remain required. They
are independent of output-language selection. Existing KIR target/feature
fields are legacy implementation details, not a requirement for new source
annotations. Directory placement never selects language features.

## C ABI and C++ interop

Ordinary `export` is source visibility and does not imply a C ABI. The current
independent frontend connects `export function` and exported top-level arrows to
scalar native C++ library APIs in `--library` mode. Aggregate/resource boundaries
and source-to-source imports remain separate work. The retained
Kinmokusei spelling publishes selected functions with `export c`:

```kinmokusei
export c("sample_add") function add(value: int64): int64 {
    return value + 1;
}
```

Fixed-width scalars, `bool`, `void`, opaque handles and contracted fixed arrays
are candidates. C++ standard-library objects, variable-length values,
callbacks, exceptions and ownership-bearing aggregates require a separate
contract or remain rejected. C ABI remains a boundary for foreign-language and
long-lived binary consumers; removing Go output does not remove `export c`.

For an explicit C name different from the internal KIR symbol, the C++ emitter
uses a private native implementation and a public C wrapper. Internal calls
keep their original identity. Byte-transport boolean inputs become logical
values before the function body runs; any nonzero byte denotes true. The C
header preserves noexcept declarations when included from C++.
Header identity follows canonical public declarations, allowing independent
APIs with the same module display name to be included together.

`import cpp` accepts both C and C++ headers. `extern "C"` functions and opaque
handles are C ABI; classes, templates, overloads and standard-library objects
use the C++ compilation model. Ownership, borrowing, lifetimes and exception
behavior are expressed with koichiro contracts:

```kinmokusei
import cpp {
    @[koichiro(returns = owned)]
    function create_user(id: int64): User;
} from "user.hpp";
```

## Target profiles and cross compilation

The compiler host is separate from the output target. Profiles select the
compiler driver, standard library, ABI family, runtime mode, target triple and
sysroot. Initial defaults are:

Kinmokusei's current project manifest already has a `[target]` section for the
Go toolchain (`goos`, `goarch`, `cgo` and build `tags`). That is existing frontend
behavior, not a new Go-output requirement. C++ profile integration needs an
explicit project-manifest migration; the examples below describe the intended
configuration rather than already-supported frontend keys.

| Target | C++ driver | Standard library / ABI |
| --- | --- | --- |
| Linux | `clang++` | `libstdc++` |
| Windows | `clang-cl` | MSVC STL / MSVC ABI |
| macOS | Apple Clang | `libc++` |
| freestanding | Clang cross driver | no hosted C++ standard library |

```toml
[target]
os = "linux"
arch = "x86_64"
profile = "clang-libstdc++"

[target.cpp]
standard = "c++20"
exceptions = false
rtti = false
```

Cross compilation adds an explicit triple and sysroot:

```toml
[target]
triple = "aarch64-linux-gnu"
sysroot = "<path-to-aarch64-sysroot>"
profile = "clang-libstdc++"
```

Directory placement never changes target semantics. Native verification reports
the selected profile, triple and sysroot and does not silently use the host.

## ABI scope

C++ ABI concerns arise at separately compiled C++ boundaries, especially with
prebuilt libraries, plugins, standard-library objects, exceptions or RTTI.
They are not a special requirement for same-profile source builds. Static and
dynamic linking both require compatible declarations and runtime libraries.

OS/architecture profiles and cross compilation remain planned. They select the
C++ toolchain and platform ABI, not a choice between Go and C++ output.
Removing Go output does not itself make arbitrary `import go` dependencies
usable from C++; Go-library import support is not promised by this policy.
