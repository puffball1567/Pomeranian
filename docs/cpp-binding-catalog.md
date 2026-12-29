# Explicit C++ binding catalogs

`internal/cppbindings` provides the binding-definition and named-import
resolution layer for the independent compiler. The C++ frontend now supports
named imports backed by an explicitly supplied catalog:

[Clang declaration discovery](cpp-header-discovery.md) can generate supported
free-function signatures for these catalogs from explicit symbol selections.
Reviewed safety/effect/noescape promises remain explicit; generated entries do
not automatically become Koichiro-verified imports.
Projects can also register a header for
[automatic scalar imports](cpp-header-discovery.md#automatic-scalar-imports).

For the optional fresh, fail-closed leaf borrow check, see
[Koichiro-annotated native imports](cpp-verified-imports.md). Ordinary imports below remain
explicitly trusted and do not inherit that verification claim.

```ts
import cpp { Change as Update } from "matrix";
function result(): int64 {
  const values = [uint32(1), uint32(2), uint32(3), uint32(4)];
  const updated = Update(values, uint32(5));
  return int64(updated[0]);
}
```

Use `kir-source -frontend <checked-frontend> -cpp-bindings bindings.json
-emit cpp program.kir`. The output still requires the native header search
paths and library/object inputs when compiled as C++; generation does not
install, discover or link dependencies automatically.

## Contract format

For C implementations, [explicit C linkage](cpp-c-linkage.md) permits ordinary
C headers without C++ exception specifiers. The source still uses `import cpp`;
the catalog selects the native linkage and the implementation is compiled as C.

```json
{
  "version": 1,
  "libraries": [{
    "name": "matrix",
    "functions": [{
      "name": "Change",
      "parameters": [
        { "name": "values", "type": "array:4:u32" },
        { "name": "bias", "type": "u32" }
      ],
      "result": "array:4:u32",
      "contract": {
        "header": "matrix/api.hpp",
        "symbol": "matrix::change",
        "effects": "stateful",
        "noThrow": true,
        "safety": "trusted",
        "trustReason": "Reviewed synchronous read-only arguments.",
        "parameterPassing": ["const-ref", "value"],
        "noEscape": true
      }
    }]
  }]
}
```

Type spellings are canonical KIR types, not source-language type syntax.
Logical library names identify catalogs, not directories to search. Header and
symbol names remain subject to KIR's relative-header and native-symbol rules.
The catalog does not prove that a header, native binary or ABI matches the
contract. Native compiler checking and artifact/target verification remain
separate requirements. `trusted` remains an explicit trust boundary, not a
Koichiro verification result.

## Resolution and rejection rules

The resolver takes a library name, public function selections, optional local
aliases and existing local declaration names. Resolution preserves request
order, creates deterministic internal wrapper names and returns independent
copies of signatures and contracts. Two different aliases may select the same
external function. Duplicate local aliases, collisions with existing names,
unknown libraries/functions and empty named imports are rejected. Generated
wrapper symbols must still be integrated into the frontend's symbol namespace;
they are not permission to concatenate unrelated KIR modules blindly.

All catalog entries are validated, including unselected ones. Missing trust
reasons, fake verified claims, throwing calls, unsupported types/ownership and
reference-retention contracts fail through the existing KIR validator. Unknown
JSON fields, duplicate JSON keys, trailing documents and reader failures are
rejected. Limits are 1 MiB input, JSON nesting depth 64, 256 libraries/functions,
256 resolved functions and 64 parameters per function.

The supported native values remain booleans, fixed-width integers and nested
fixed arrays; void is accepted only as a result. No automatic C++ signature
discovery, general class binding, mutable reference, arbitrary resource transfer or source
manual-memory syntax is enabled by this layer.

String-bearing fixed arrays require explicit
[`array-value`/`array-const-ref` contracts](cpp-foreign-array-values.md),
including `resultPassing: "array-value"` for owning array results.
Read-only native views of those values use
[`array-const-span` or `array-const-span-fixed`](cpp-foreign-array-spans.md).

For native pointer-plus-element-count parameters, use
[`const-buffer`](cpp-foreign-const-buffer.md). One fixed scalar array expands
to `const T*` and `std::size_t`; the caller supplies no separate length.

For one native pointer without a count, use explicit
[scalar, optional-scalar or fixed-array pointer inputs](cpp-foreign-pointer-input.md),
including explicitly optional arrays with or without a native element count.
Wrapper-local snapshots and mandatory noescape contracts keep source callers
independent of native allocation/release and record layout.

For length-delimited string bytes, use
[`string-buffer`](cpp-foreign-string-buffer.md). This expands a string to
`const char*` and its byte length, preserving embedded NUL.

## Frontend transport and integration boundary

Native functions with trailing output parameters can use
[`out-value` and `out-buffer` result contracts](cpp-foreign-out-results.md).
The source sees an ordinary integer/array return value; initialized output storage
and its capacity are supplied by the generated wrapper, with mandatory noescape
and nonthrowing contracts.

Native functions that mutate their first pointer parameter can use
[`inout-value` and `inout-buffer`](cpp-foreign-inout.md) to return an updated
copy of a scalar or fixed array. The source caller supplies a value, not a
pointer, and retains its original value.

Native integer status returns use explicit
[`out-value-status`/`out-buffer-status` contracts](cpp-foreign-out-status.md).
The private prelude transports their structural `{status; value}` result; this
does not enable implicit native record ABI parameters or results.

Multiple trailing scalar pointers use
[`out-fields`/`out-fields-status`](cpp-foreign-out-fields.md) with explicit
`outputFields` order. Resolved import aliases own independent copies of this
mapping. Source record order never determines native pointer order.
An optional [`outputPassing` list](cpp-foreign-output-passing.md) selects scalar
pointers, C++ scalar references or independent pointer/capacity buffer pairs.
Resolved aliases independently own this list as well as the field order.
An optional [`nativeArgumentOrder`](cpp-foreign-argument-order.md) permutes the
fully expanded native inputs and outputs without changing source evaluation
order. Its list is independently copied for each resolved alias as well.

The driver validates the entire catalog, writes a private temporary declaration
prelude, and passes it to the checked C++ frontend. The frontend resolves import
selections against these declarations before type checking; the driver's KIR
decoder then validates all emitted contracts again. The prelude is removed on
success or failure. It is a private compiler protocol, not source syntax.

Imports support named selections, `as` aliases and trailing commas. Imported
functions can be called from normal functions or exported wrappers. Missing
catalog entries, duplicate aliases/local declarations, invalid argument types
and selecting an imported function as the executable entry are rejected.
Ordinary scoped function values can shadow an imported name. A direct imported
declaration is not itself an exported library API. Imported functions retain
the native effects and explicit trust metadata through KIR lowering.

Fixed-array arguments additionally support `parameterPassing: ["const-span"]`
for native dynamic-extent `std::span<const Element>` parameters. Like const
references, these require `noEscape: true` and borrow only wrapper snapshots.
The `const-span-fixed` mode selects the source array's exact native extent.
See [native reference/view contracts](cpp-foreign-const-ref.md) for restrictions.

Source strings use explicit [string argument modes](cpp-foreign-string-parameters.md):
`string-view`, `string-const-ref`, `string-value` or checked `c-string`. Borrowed parameters require
non-retention as an explicit trusted promise; by-value arguments move wrapper
snapshots without consuming caller variables.
Owning `std::string` results use
[`resultPassing: "string-value"`](cpp-foreign-string-result.md).
Exact `std::string_view` results can instead use
[`string-view-copy` with an explicit copy-lifetime promise](cpp-foreign-view-result.md).
Both produce owning source strings. Exact const-reference returns use the
separate [const-ref-copy contract](cpp-foreign-reference-result.md), also for
supported scalar and fixed-array values. Borrowed flat integer-pointer results
use separate [fixed-extent pointer-copy contracts](cpp-foreign-pointer-result.md)
under C or C++ linkage. Other raw pointer and writable-reference results remain
rejected; native ownership transfer is not inferred.
[Scalar and optional pointer-copy modes](cpp-foreign-optional-pointer.md) also
support integer values and explicit `{present; value}` results. Nullable arrays
distinguish absence from a present empty array without exposing native addresses.

Read-only native spans can be copied to fixed arrays with
[`array-span-copy` or `array-span-fixed-copy`](cpp-foreign-span-result.md).
Dynamic result lengths are checked before element access.

Explicit scalar, owning string and fixed-array type arguments can select
[native function-template specializations](cpp-foreign-template.md) through
`templateArguments`. Mixed type/constant arguments use
[`templateSpecialization`](cpp-foreign-template-constants.md).
Calls remain concretely typed source functions.

The catalog decoder itself does not parse headers. Optional Clang discovery
supports the selected scalar free-function slice above. General class bindings,
arbitrary-owner/mutable/reference-result signatures, general template discovery and verified borrowing
remain unsupported. No source unsafe/manual-memory path is enabled. This
bounded free-function connection counts as partial source support, not full
C++ interoperability.

### Native enums

[Native enum contracts](cpp-native-enums.md) preserve C++ enum identity
and exact fixed-width representation. Value calls use `CppEnum` or `CppUnscopedEnum` types. Named
enumerators use pure zero-argument `enum-member` bindings. Explicit
`enumValue`/`enumFromValue` conversions keep integer and enum values separate.
The profile includes private fixed-array/record storage and excludes public
native-enum ABI, enums without fixed bases and unreviewed comparison overloads.

### Inline native class owners

[Class discovery](cpp-class-discovery.md) can generate eligible constructor and
method definitions for this profile, including checked receiver constness.

The independent Pomeranian frontend additionally accepts explicit move-only native
class bindings. A type alias identifies the header and qualified class name:

```typescript
import cpp { Create, Read, Add } from "counter";
type Counter = CppObject<"native_counter.hpp", "native_fixture::Counter">;

function change(c: Counter, amount: int64): void {
  Add(c, amount);
}
function result(): int64 {
  let c = Create(7);
  change(c, 3);
  return Read(c);
}
```

These are catalog-defined constructor/method functions, not automatic header
discovery, `new Counter()` or `c.method()` syntax. Ordinary aliases, private
helper signatures and source-module imports preserve the native type.

The canonical KIR type is
`cpp-owned:{"header":"native_counter.hpp","symbol":"native_fixture::Counter"}`.
Catalog parameter/result fields carry this as a JSON string, with JSON escaping.
`CppObject` is the frontend spelling, not the catalog type spelling.

Each contract has `objectOperation` set to `constructor`, `const-method` or
`method`. Constructors return that owner type; `symbol` is its qualified class
name and arguments are fixed-width scalar values. Methods take the owner as
their first parameter, followed by scalar arguments, and return a scalar or
void; `symbol` is the unqualified method name. All three require the matching
header, `effects: "stateful"`, `noThrow: true`, `noEscape: true`,
`safety: "trusted"` and a nonblank `trustReason`. They use C++ linkage and do
not combine with template or additional marshalling modes. Scalar parameters
and results include boolean, eight fixed-width integers, float32 and float64.
`parameterPassing` may be omitted for all-value arguments. When present, it
matches the complete wrapper parameter list: instance methods start with
`"receiver"`, followed by `"value"` or `"const-ref"` for each scalar argument;
constructors contain only their scalar modes. For example, a method with one
read-only scalar reference uses `["receiver", "const-ref"]`. The wrapper's
scalar parameters are independent by-value snapshots; a native const reference
borrows only that snapshot during the call. Reference results and mutable
native scalar references remain unsupported in this owner profile.
Borrow modes for the owner are inferred from
the operation: read-only for const methods, mutable for methods. Ordinary
helpers propagate those modes without user-written ownership annotations.

The emitted wrapper stores the class inline, does not allocate a wrapper box,
deletes copying and automatically destroys its value. C++ type-trait assertions
require a move-only class with nonthrowing move construction, move assignment
and destruction. Constructor overload resolution is delegated to C++, with a
nonthrowing-construction assertion for the actual scalar lvalue arguments.
Read-only reference arguments are explicitly cast to the selected const
reference type, including constructors with competing mutable-reference
overloads. This preserves the selected reference qualification without borrowing
application storage or adding reference counting.
Methods use an exact `noexcept` pointer-to-member signature, including constness;
incompatible native headers fail compilation instead of relying on casts of
object memory or unchecked ABI assumptions.

For a discovered inherited method, `declaringClass` names the C++ base that
declares the method. The first parameter remains the derived owner. The
adapter checks the accessible, unambiguous base relationship and selects the
method through the derived class using a pointer of the declaring class.
[Inherited methods and class using declarations](cpp-class-discovery.md#inherited-methods).

Whole-owner transfers, returns, replacement, scopes and early-return cleanup
use the KIR ownership checks. Updating a const binding, using a moved owner or
conflicting read/mutable/consume aliases is rejected. Read results can be staged
in source order without copying their receiver. [Stable owner argument
sequencing](cpp-owner-arguments.md) also admits an existing native-owner
variable alongside independent stateful value arguments in direct nongeneric
calls. Owner temporaries, fields and generic/indirect owner calls retain their
separate sequencing limits. Native owners are currently hosted, private implementation values;
public C++/C signatures, aggregate/container storage, callback capture,
reference/owner-valued native results, general templates, copyable/nonmovable
classes and external custom-deleter protocols remain unsupported.

The native nonescape/behavior assertions are explicit trusted contracts, not
Koichiro-verified native API proofs. Koichiro is run before C++ compilation, followed
by differential and memory checks; it does not turn this trusted boundary into
general lifetime inference. Tests and executed results are recorded separately
in `docs/koichiro-compiler-verification.md`.

Tests cover valid resolution, copy isolation, 18 invalid contract cases,
name-resolution failures, malformed/oversized input, duplicate safety keys and
the 256/257-definition and selection boundaries. Source integration tests add
native C++ execution, library wrappers, rejection cases and compiler memory
checks for the import/prelude path.

### Recorded verification

For the initial catalog-only stage on 2026-09-21, race-enabled tests passed for `internal/cppbindings` (1.136 s),
`internal/sourcecompiler` (1.030 s), `tools/kir-source` (1.012 s) and
`tools/coverage-report` (15.123 s). The catalog boundary and resolution tests
passed; existing source progress counts were unchanged. No new native code was
compiled or executed in this increment, so this is not an additional Koichiro,
ASan, LSan or Valgrind result. Temporary Go build caches were removed.

The source integration was verified on 2026-09-21–22. Imported native calls
matched handwritten Go for 203 inputs in five native configurations. Compiler
and generated-code memory checks passed; details and checker provenance are
recorded in [compiler verification](koichiro-compiler-verification.md). Final
race-enabled catalog, source driver, CLI and coverage-report tests passed
(1.146 s, 1.035 s, 1.013 s and 17.110 s respectively). The independent source
checklist now has 21 partial and 25 pending goals, with 2 complete out of 48.
