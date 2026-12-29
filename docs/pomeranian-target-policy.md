# Pomeranian output and ABI policy

The Pomeranian compiler, `pomec`, generates C++20. Its frontend parses and
checks Pomeranian source, then lowers it to KIR, the compiler's intermediate
representation. The C++ backend consumes validated KIR. For a
[native build](native-build.md), Koichiro checks the generated C++ before
compilation and linking. A failed check stops the build.

## Output direction

Pomeranian targets C++. The [retained compiler development notes](legacy-development.md)
cover earlier Go and Nim experiments. Those paths do not define Pomeranian
syntax, semantics or supported output formats.

## C++ language foundation

Pomeranian uses static types and TypeScript-like syntax. The low-level API
preserves distinctions that affect C++ behavior, including values, references,
pointers, constness, copies, moves and layout. The compiler must reject
unsupported operations when it cannot preserve their meaning.

Programmers choose how to manage memory. Higher-level APIs can encapsulate
allocation and release. Both layers use the same Koichiro checks. See the
[memory policy](memory-management.md) for supported operations and limits.

## Native correspondence

A low-level mapping preserves the observable behavior of the corresponding
C or C++ construct on the selected target. This includes result types and
values, overload selection, native layout and calling convention, pointer
identity and aliasing, and copy, move and destruction behavior where
observable. A header declares the native contract. Koichiro checks supported
uses against it and rejects operations that fail verification.

The compiler can change private representations and call conventions when
the change preserves observable behavior and public signatures. For example,
an eligible private direct-call helper can receive a read-only string or
record by `const&` in generated C++. The source parameter has value semantics.
That lowering must preserve independent snapshots where a later operation
could observe a difference. Exported signatures and address-taken functions
keep their declared passing conventions. In-place append and moves from a
returned spread must preserve evaluation order, independent values and
observable cleanup. See the
[record and string optimization evidence](verification/record-storage-and-conversions.md).

### Numeric and control-flow targets

The low-level numeric target follows the selected C++ implementation's
implicit conversions, integral promotions and usual arithmetic conversions.
Ordinary calls, initialization, assignment and return use a common
conversion analysis, including integral conversions that can narrow. Each
context applies its C++ rules. List-initialization applies the C++ narrowing
restrictions, including the constant-expression exceptions. For example,
initializing an `int32_t` from a runtime `int64_t` can use an ordinary
implicit conversion, while the corresponding C++ list-initialization
rejects it. See [C++ integral conversions](https://timsong-cpp.github.io/cppwp/n4861/conv.integral)
and [list-initialization](https://timsong-cpp.github.io/cppwp/n4861/dcl.init.list).

Use the same candidate viability and conversion-ranking rules for one or
several overload candidates. For `f(int32_t)` and `f(bool)`, an
`int64_t` argument can reach both candidates at conversion rank, making
the call ambiguous. Conversion safety diagnostics apply to the C++ result
of resolution. A failed safety check rejects the selected call, and the
ambiguity diagnostic remains when C++ cannot choose. See
[current call selection](cpp-module-overloads.md#numeric-arguments) and
[C++ conversion ranking](https://timsong-cpp.github.io/cppwp/n4861/over.ics.rank).

`uint8_t(200) + uint8_t(100)` has an `int` result of 300 on supported
native targets. An explicit conversion of that result to `uint8_t` gives
44. Keep ordinary unsigned arithmetic's modulo behavior and provide
explicit wrapping or checked operations for code that needs those
contracts. Signed arithmetic overflow, a signed quotient outside the
promoted result type's range, and negative or out-of-width shift counts
follow C++20's undefined-behavior rules. Verify the relevant preconditions
with Koichiro and record which cases it can diagnose on the promoted
operands. Checks need visibility into the native operations before any
lowering that would mask an invalid input by wrapping or normalizing it.
Koichiro v0.6.0 diagnoses none of these cases; the frontend rejects their
constant forms, and the generated code stops the program on an invalid
divisor or shift count. Signed overflow is not checked at run time. See the
[recorded coverage](verification/integer-promotions.md#koichiro-coverage-of-undefined-operations).
Use verified guards or explicit checked operations where a required
precondition needs to be established. See
[current integer behavior](cpp-integer-conversion.md#integer-operators-promotions-and-literals),
[C++ integral promotions](https://timsong-cpp.github.io/cppwp/n4861/conv.prom),
[expression rules](https://timsong-cpp.github.io/cppwp/n4861/expr.pre),
[division](https://timsong-cpp.github.io/cppwp/n4861/expr.mul) and
[shifts](https://timsong-cpp.github.io/cppwp/n4861/expr.shift).

An integer-to-integer conversion can change the value under a defined C++20
rule. A floating-to-integer conversion whose truncated value is outside the
destination's range has undefined behavior. Preserve the distinction in
diagnostics and in checked conversion APIs. See
[C++ integral conversions](https://timsong-cpp.github.io/cppwp/n4861/conv.integral)
and [floating-integral conversions](https://timsong-cpp.github.io/cppwp/n4861/conv.fpint).

Type native integer literals before applying destination or overload
context. Use the C++ candidate list for the literal's base and suffix,
selecting the first type on the target that can represent its value.
For unsuffixed decimal literals the list starts with `int`, `long`
and `long long`. For example, `7` has type `int`, and `3000000000`
has type `long` under LP64 and `long long` under LLP64. Keep native
type identity and conversion rank even when two types have equal width.
Apply the rule to inferred variables such as `let x = 7` as well as
call arguments. Record the source compatibility change in the release
notes, with migration diagnostics for changed inferred types and overload
selection where the old and new behaviors can be determined. See
[C++ integer literals](https://timsong-cpp.github.io/cppwp/n4861/lex.icon).

A native `switch` uses case expressions that meet the converted constant
expression rules. Runtime case matching is a Pomeranian extension. Native
constructor delegation initializes the same object and preserves observable
construction and cleanup order. An omitted base initializer uses the
applicable default constructor when C++ would accept one. A native library
mapping such as `std::sin` preserves its accepted input types, including the
integer input form. See [runtime case labels](cpp-switch-joins.md#runtime-labels),
[constructor delegation](cpp-class-constructor-delegation.md),
[C++ switch rules](https://eel.is/c++draft/stmt.switch),
[C++ base and member initialization](https://eel.is/c++draft/class.base.init)
and [std::sin overloads](https://en.cppreference.com/cpp/numeric/math/sin).

## C ABI and C++ interop

Use `import cpp` for [C++ bindings](cpp-binding-catalog.md) and
`import c` for [C declarations](c-imports.md). The generated C++ links
against the existing library. Ownership, borrowing and exception behavior
must agree with the library's contracts.

In library mode, ordinary `export` publishes a native C++ API. Use
[`export c`](cpp-source-cabi.md) to also expose a supported function to C.

```ts
export c function sample_add(left: int32_t, right: int32_t): int32_t {
  return left + right;
}
```

The C header declares the selected functions. Internal calls retain their
KIR identity. The current C export profile transports booleans as bytes and
orders structural record fields by name. C++ consumers see `extern "C"` and
`noexcept` declarations. The [C export compatibility plan](cpp-source-cabi.md#native-abi-compatibility)
describes native boolean types, ordered ABI records and migration.

### Checked C bindings and adapters

A direct native binding preserves the C declaration, including nullable
pointers, by-value versus pointer passing, layout, and both the status
result and output parameters of a call. Ownership contracts express
borrowing, retention, transfer and release. For example, a pointer produced
through `T **` retains its native status result, and the success and
ownership contract determines when that pointer may be adopted. An
`@allocator` pointer is held by an owner equivalent to `std::unique_ptr`
with the paired release function as deleter, the C++ form of that
contract; a project can select manual release to keep the raw pointer
contract instead. Native
bit-fields carry their declared width, and their reads and writes follow
the selected ABI and C compiler rules. Direct bindings describe their
verification scope and trusted library contracts.

The [C importer](c-imports.md#native-bindings-and-adapters) also provides
adapters with their own contracts. These include optional value records for
nullable buffers, fixed rows copied into C storage and optionally written
back, and retained callbacks
delivered through a bounded queue. Likewise, a checked atomic handle can
return `{ok, value}` while the native lock-free query on a valid object
returns a boolean. For each adapter, document copies, lifetimes, status
handling and scheduling where they affect callers. Coverage evidence for
direct interop requires the native type and observable behavior to be
preserved.

## ABI scope

Static and dynamic linking both require compatible declarations and runtime
libraries. Check the [native build requirements](target-toolchains.md)
when passing C++ objects to a separately compiled library.
