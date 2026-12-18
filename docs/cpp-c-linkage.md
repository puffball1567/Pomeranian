# Importing C implementations through the C++ backend

For handles, structs, enums and floating-point values, use
[`import c`](c-imports.md). This page describes the catalog contracts.

Pomeranian declarations can use [C and C++ scalar names](native-type-names.md).
Binding catalogs continue to use KIR type identifiers, such as `u64` for
`uint64_t`.

Binding contracts accept `languageLinkage: "c"`. Omission or `"cpp"` retains
the existing C++ rules. Source syntax stays `import cpp { Sum } from "sample"`.
For an ordinary C declaration `uint64_t sample_sum(uint64_t, uint64_t)`, a
catalog function can use:

```json
{
  "name": "Sum",
  "parameters": [{"name": "a", "type": "u64"}, {"name": "b", "type": "u64"}],
  "result": "u64",
  "contract": {
    "header": "sample.h",
    "symbol": "sample_sum",
    "languageLinkage": "c",
    "effects": "pure",
    "noThrow": true,
    "safety": "trusted",
    "trustReason": "Reviewed synchronous integer operation without callbacks or nonlocal exits."
  }
}
```

The backend includes the header inside `extern "C"`, once per module. Conflicting
C/C++ linkage assignments to the same header are rejected. Compile the C
implementation as C and link it with generated C++; the implementation need not
compile as C++. The fixture deliberately requires C11 syntax. Data models,
calling conventions and library build compatibility still need compatible targets.

Supported results are fixed-width integers and void. Parameters include fixed-width
integers by value, read-only integer-array `const-buffer`, byte-counted
`string-buffer` and checked `c-string` arguments. Borrowed modes retain their
explicit `noEscape` requirement and existing length/NUL rules.
[Caller-owned output results](cpp-foreign-out-results.md) additionally adapt
trailing scalar pointers or pointer/capacity pairs to ordinary integer/array
return values. [Status-and-output modes](cpp-foreign-out-status.md) preserve
an exact integer status and output in a source wrapper record without importing
a native struct ABI. Explicit [borrowed pointer-copy results](cpp-foreign-pointer-result.md)
also produce fixed integer arrays with extent/lifetime contracts and nonempty-null
checks. Arbitrary mutable input buffers, ownership-bearing pointer returns, C records,
booleans, variadic calls and resource ownership remain unsupported.
The [scalar and optional copy modes](cpp-foreign-optional-pointer.md) also support
borrowed integer pointers and nullable scalar/array results; their presence flag
is a source wrapper value, not a C boolean or record ABI parameter/result.

[Read-only pointer inputs](cpp-foreign-pointer-input.md) additionally adapt
scalar values, explicit optional scalar records and uncounted fixed arrays to
one `const T*` argument. Optional flags stay inside the wrapper; they do not
add a C boolean or record parameter. Empty arrays pass null, with no implied
terminator or additional length argument.
Explicit optional fixed arrays can instead pass a nonnull present-empty sentinel,
or pass pointer and element count together. Their source presence record is
still never imported as a C struct parameter.

[Value-returning mutable-pointer adapters](cpp-foreign-inout.md) also accept
ordinary C functions with scalar pointer inputs or flat array pointers, with
or without an element-count argument, that they update synchronously. The
wrapper returns the updated copy; source callers never supply an address or
release storage. Mutable C++ references remain C++-only.

[Multiple scalar output parameters](cpp-foreign-out-fields.md) also map to
wrapper records under explicit native field order, with or without a status.
[Buffer output fields](cpp-foreign-output-passing.md) may be mixed with scalar
pointers. The separate scalar-reference mode remains C++-only.
[Explicit argument placement](cpp-foreign-argument-order.md) supports output-first,
interleaved and count-before-pointer declarations under either linkage.

C cannot express C++ `noexcept`. C linkage therefore checks exact native
parameter/result types without requiring an exception specifier. `noThrow: true`
remains an explicit trusted behavioral contract, not proof of implementation
behavior, prevention of `longjmp`, or permission for callbacks to propagate
exceptions. C++ linkage still requires the exact nonthrowing pointer signature.

C linkage rejects namespaces, template arguments, C++ reference/span/value-string
modes. The `until-copy` result lifetime is supported only for the explicit
pointer-copy contracts. Headers must be parseable by C++ under C linkage;
C-only header constructs may still need a compatible declaration header. Header
discovery, macros/inline API import and dependency building remain separate work.

Tests combine separately compiled C11 functions and a C++ template in one program,
compare with handwritten Go, reject native signature mismatches, preserve C++
`noexcept` checks, and cover serialization/catalog isolation and compiler cleanup.
Executed results appear in [compiler verification](koichiro-compiler-verification.md).
