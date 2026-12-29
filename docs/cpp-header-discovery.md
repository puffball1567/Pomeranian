# Clang declaration discovery

[Native class operations](cpp-class-discovery.md) additionally cover eligible
public constructors and methods through existing automatic owners, including
[methods inherited through public base classes](cpp-class-discovery.md#inherited-methods).
[Scoped native enums](cpp-native-enums.md#declaration-discovery) additionally
support explicit enum-member selections and enum-valued free/static calls.

`pomeranian-bindings` reads selected native declarations through Clang and generates
the existing version-1 [binding catalog](cpp-binding-catalog.md). The catalog is
then supplied to the normal Pomeranian compiler. Source syntax stays `import cpp`.
Signature discovery does not infer ownership, purity, non-retention or Koichiro
verification. Reviewed contracts remain explicit inputs.

## Automatic scalar imports

Register a reviewed header once in the project configuration. The compiler
uses Clang to discover each requested declaration from the entry file and its
source dependencies. Reusing the same C++ function under multiple source
aliases requires only one discovery.

```json
{
  "version": 1,
  "entry": "main.pome",
  "includeDirs": ["native"],
  "cppHeaders": [
    {
      "name": "demo",
      "header": "demo.hpp",
      "namespace": "vendor::demo",
      "trustReason": "Reviewed this header's scalar API as a native trust boundary."
    }
  ]
}
```

```ts
import cpp { add as sum } from "demo";

function result(): int64 {
  return sum(20, 22);
}
```

`pomec run -project pomeranian.json` discovers `vendor::demo::add` using
the configured native include paths and definitions. Omit `namespace` for
global C or C++ functions. Supply the usual linker inputs for APIs defined
outside the header.

Automatic discovery supports unambiguous free functions taking scalars or
fixed-base enums by value and returning a scalar, fixed-base enum or `void`.
For a C++ function declared with
`noexcept(expression)`, Clang checks the generated nonthrowing function pointer
using the same header, definitions and target as discovery. A potentially
throwing declaration fails before a binding is returned. Ambiguous overloads,
borrows, classes and ownership transfers require reviewed selections.
Existing `cppBindings`
entries take precedence for the same library and name. Automatically
discovered calls are stateful, use the registered trust reason and go
through the normal Koichiro check on the generated C++ before native build.

An inline C++ namespace can be omitted from the configured namespace, as
in an ordinary C++ call. For example, a declaration in
`vendor::v2::math` with `inline namespace v2` can be discovered through
`"namespace": "vendor::math"`. Discovery keeps the declaration's lexical
namespace when resolving its types. It also collects overloads from both
enclosing and inline namespaces. Automatic imports require one candidate,
and an explicit discovery plan can select an exact signature when the
overload is distinguishable. Clang checks the generated adapter using the
requested public spelling.
[Inline namespace example](../internal/cppfrontendtest/testdata/automatic_inline_imports/main.pome) and
[verification](verification/inline-namespace-discovery.md).

If a registered namespace exposes a free function with `using engine::advance;`,
import `advance` from that namespace's library name. Clang resolves the public
name to its visible declarations, including through chained `using`
declarations and inline namespaces. Automatic imports require one declaration
and apply the usual by-value type and `noexcept` checks. A discovery plan
can select re-exported overloads by exact `signature` and give them distinct
binding names. Specify `parameterPassing` to distinguish a value overload
from a `const-ref` overload with the same Pomeranian parameter type.
Reference parameters retain the existing `noEscape` requirement.
[Namespace function re-export example](../internal/cppfrontendtest/testdata/automatic_using_functions/main.pome)
and [verification results](verification/native-using-functions.md).
[Explicit overload plan](../internal/cppfrontendtest/testdata/automatic_using_functions/overloads.json)
and [overload verification results](verification/native-using-overloads.md).

The configured `namespace` can also be an alias from the C++ header, for
example `namespace api = engine::control;`. When a header is registered with
`"name": "api"` and `"namespace": "api"`, the import
`import cpp { State, next } from "api";` resolves through that alias. An alias
can name an enclosing namespace or be declared inside an inline namespace. Clang
resolves the full public spelling for functions and fixed-base enum types.
[Namespace alias example](../internal/cppfrontendtest/testdata/automatic_namespace_aliases/main.pome)
and [verification results](verification/native-namespace-aliases.md).
Reviewed selections can also name public
[class operations through a namespace alias](cpp-native-nested-classes.md#namespace-aliases).

[Computed `noexcept` example](../internal/cppfrontendtest/testdata/automatic_noexcept_imports/main.pome)
and [verification](verification/computed-noexcept-discovery.md).

The regression suite covers a relative source module, repeated selections with
aliases, preprocessor definitions, and comparison with handwritten C++. It
also checks diagnostics for missing symbols, overloaded functions, reference
parameters and throwing declarations.
[Automatic scalar import test](../internal/cppfrontendtest/automatic_imports_test.go)

The original scalar import verification used Kenbi 0.3.2 from
`3242919cbd74f5610d3ea1ecfc2cc7ffbbea4b1b`, with checker SHA-256
`7a4d07055a387f5b05504e3437838e65fd1af25248ca05d36c83a9ed2a4fe6c0`.
The ownership, bounds and initialization gate passed its positive control and
reported zero Red findings across 244 frontend translation units.
The generated program matched handwritten C++ and passed ASan/UBSan and
Valgrind. Standalone LeakSanitizer was blocked by the verification
environment's ptrace restrictions.

## Reviewed project selections

Use `cppHeaders[].selections` to register specific C++ declarations without
generating a separate catalog. Each entry uses the same fields as an explicit
discovery plan. For example, a method in a move-only native owner can use the
following project configuration:

```json
{
  "version": 1,
  "entry": "main.pome",
  "cppHeaders": [{
    "name": "vault",
    "header": "api.hpp",
    "selections": [{
      "name": "Read",
      "symbol": "facade::v2::objects::Item::read",
      "noEscape": true,
      "trustReason": "Reads the live owner without retaining references."
    }]
  }]
}
```

Use `import cpp { Read } from "vault";` in Pomeranian, then call
`Read(item)` with an owner from the corresponding constructor or factory
selection. Use the full C++ spelling in `symbol`. The compiler discovers
requested names during `pomec check`, `pomec emit`, `pomec build` and
`pomec run`. A selection can name an exact overload, constructor, method,
factory or scoped enumerator. Its own `trustReason` and any required
`noEscape` promise apply.

An explicit catalog entry in `cppBindings` takes precedence over a project
selection with the same library and name. Set a header-level `trustReason`
to also allow scalar and enum discovery for names outside the selection list.
The header's `namespace` applies to that fallback. Omitting the header-level
`trustReason` limits discovery to the listed selections.

[Complete project](../internal/cppfrontendtest/testdata/native_namespace_classes/pomeranian.json)
and [verification](verification/reviewed-project-imports.md).

## Explicit declaration selections

For example, a header can expose:

```cpp
#include <cstdint>
namespace demo {
inline std::uint64_t mix(std::uint64_t x, const std::uint64_t& y) noexcept {
  return (x ^ y) + std::uint64_t{17};
}
}
```

The selection plan names the native declaration and its source-facing name:

```json
{
  "version": 1,
  "library": "demo",
  "header": "api.hpp",
  "functions": [{
    "name": "Mix",
    "symbol": "demo::mix",
    "noEscape": true,
    "trustReason": "Reviewed synchronous scalar reference is never retained."
  }]
}
```

Parameter names, types, arity, passing modes and result type come from Clang.
Effects default to `stateful`; `pure` must be explicitly requested after review.
Generated parameter names are stable `p0`, `p1`, etc., including unnamed or
source-keyword native parameters. Outputs are deterministic and pass the normal
catalog/KIR validator, including every selected entry, before being returned.
The tool also asks the same Clang to syntax-check the generated exact-signature
adapters against the actual header. Deleted, immediate-only or otherwise
unaddressable declarations cannot escape as apparently usable bindings. Both
queries are declaration/semantic checks without native object-code generation.

```sh
go run -buildvcs=false ./tools/pomeranian-bindings \
  -plan examples/native-discovery/selections.json \
  -I examples/native-discovery > bindings.json

go run -buildvcs=false ./tools/pomec \
  -frontend <checked-frontend> -cpp-bindings bindings.json \
  -executable examples/native-discovery/main.kirsrc > program.cpp
```

Native compilation still needs the header include directory. Run Koichiro before
building/executing generated C++, as in the compiler's verification workflow.
Discovery itself invokes Clang with `-fsyntax-only` and AST JSON output; it does
not generate native object code, run API functions, install or link libraries.
`-I` and `-D NAME=TOKEN` are repeatable. `-clang`, `-target` and `-sysroot` select the declaration
toolchain explicitly. The later native build must use a compatible target,
headers and toolchain; discovery is not a cross-target execution proof.

## Supported declaration slice

- Named free functions, nested named namespaces, inline namespace lookup for
  free functions and their typedefs, and repeated declarations.
- Typedef/using aliases resolving to exact native scalar types.
- Boolean, signed/unsigned 8/16/32/64-bit integers, float/double and void results.
- Scoped enum identities with target-exact fixed integer representations, named
  members selected with `kind: "enum-member"`, and enum-valued free/static calls.
- By-value scalar parameters, plus scalar const references with an explicit
  `noEscape` promise. The wrapper borrows its own value snapshot.
- Bare/resolved literal `noexcept` C++ declarations, plus computed `noexcept`
  on by-value scalar free functions checked by live Clang discovery. C-linkage
  no-throw behavior remains a reviewed promise.
- Exact overload selections. No implicit conversion ranking is reimplemented.

An overload selection supplies canonical KIR types, for example:

```json
"signature": { "parameters": ["i64"], "result": "i64" }
```

When value and const-reference overloads share these types, additionally select
`"parameterPassing": ["value"]` or `["const-ref"]`. A noescape promise never
silently chooses an overload. Ambiguous, missing or unsupported selections fail
without partial catalog output. Native C++ still performs exact function-pointer
and nonthrowing checks when compiling generated wrappers.

Target probes use the same Clang translation unit to determine the native
representations of `std::intN_t`/`std::uintN_t`. Equal width alone is insufficient:
`long` and `long long` need not be interchangeable in a C++ function pointer.
Only exact supported representations map; other nominal types reject instead
of silently casting a different ABI. These checks preserve target distinctions
without assuming the compiler tool's host integer layout.

Live discovery supports `noexcept(condition)` in the existing explicit
free-function and static-method profiles. This includes supported array and
string arguments, native owner arguments and results, and explicitly selected
reference copies. Clang checks the exact pointer with the supplied header,
target, and definitions. Both discovery and the generated adapter check that
adding `noexcept` to the pointer type preserves the selected C++ declaration
when a competing template overload is available.
[Verification](verification/computed-value-noexcept-discovery.md)

## Remaining work and limits

General class layouts and inheritance, generic templates, enums without a fixed base,
arbitrary record and pointer types, function pointers, variadic functions, and
internal-linkage functions remain outside discovery. The
[free value profile](cpp-native-free-values.md) describes the supported string,
array, and reference argument modes.
Live Clang discovery supports computed `noexcept` on selected
[native class methods](cpp-class-discovery.md#overloads-and-lifetime-rules).
Computed exception specifications on constructors and nondefault calling
conventions remain outside discovery.
Anonymous namespaces and local declarations are not exposed. Public class
operations use the separate class profile linked above. Discovered wrappers
retain full native arity, even when the C++ declaration has default arguments.
Mixed C/C++
linkage selections in one header retain the existing
catalog restriction. A bare C header needs its normal C++ linkage guards or an
adapter; source `import cpp` is unchanged.

Plans are strict JSON, limited to 1 MiB and 256 selections. Namespace-filtered declaration captures share a
64 MiB budget, diagnostics are bounded at 64 KiB per query, the visited declaration
inventory at 250,000 nodes/256 namespace depth, and the full query operation at
two minutes. There is no
persistent AST cache. The plan/AST query is separate from Koichiro's narrower
borrow-verification profile for `// @koichiro` native imports; generated `trusted` contracts
do not automatically satisfy that profile.

See the [runnable example](../examples/native-discovery/main.kirsrc) and
[executed verification](verification/header-discovery.md).

The primary command is `pomeranian-bindings`. The previous
`hakuryu-bindings` entry remains available with the same options and generated
catalog content; only its help/usage label retains the compatibility name.

## Automatic scoped enum imports

A `cppHeaders` entry named `modes` for `modes.hpp` in namespace `app`
lets source select `app::Mode` by its short name:

```ts
import cpp { Mode, echo } from "modes";

function initialMode(): Mode {
  return echo(Mode.Ready);
}
```

Clang resolves the exact fixed-width integer representation. It also
resolves a C++ type alias to its declaring enum, including declarations
in inline namespaces. A source alias such as `Mode as DeviceMode`
gives the same enum a local spelling. Types can be forwarded through
`export type { DeviceMode }` and used in native aggregate fields.
For a namespace that forwards `app::Mode` with `using app::Mode;`, register
that namespace in `cppHeaders` and import `Mode` by the same short name.
Chained C++ `using` declarations retain the original enum identity, including
when the declaration lives in an inline namespace.
The forwarded name can also be an alias declared with `using State = Mode`
or `typedef Mode State`. Register the namespace that exposes `State`, then
write `import cpp { State }` and use members such as `State.Ready`.
[Alias re-export example](../internal/cppfrontendtest/testdata/automatic_enum_alias_exports/pomeranian.json)
and [verification results](verification/native-enum-alias-exports.md).
A provider header and a separate facade header can import the same scoped
enum. Discovery checks the defining location, underlying type and enumerator
values for each header. The original dependency paths remain available even
when the source compiler uses one type for both imports.
[Cross-header verification](verification/native-enum-headers.md).

A forward-only header can share a scoped enum with a header that provides
its definition. Discovery follows Clang's redeclaration chain and associates
the forward declaration with a single observed definition. An empty
definition counts as a definition when checking for conflicts.
[Forward declaration example](../internal/cppfrontendtest/testdata/automatic_enum_forward/pomeranian.json)
and [verification results](verification/native-enum-forward.md).
A discovered type also exposes its enumerators through that local name,
for example `DeviceMode.Ready`. Clang compiles the corresponding native
enumerator expression. The source compiler diagnoses unknown members.

This path accepts scoped enums, [unscoped enums with an explicit integer base](cpp-native-enums.md#unscoped-enums) and unambiguous nonthrowing by-value functions. Borrowed parameters and separately named enumerator imports
use reviewed binding catalogs. A type import adds no native call or
ownership contract. [Example project](../internal/cppfrontendtest/testdata/automatic_enum_members/pomeranian.json)
and [verification results](verification/native-enum-member-values.md).
See also the [namespace re-export example](../internal/cppfrontendtest/testdata/automatic_enum_using/pomeranian.json)
and its [verification results](verification/native-enum-using.md).
