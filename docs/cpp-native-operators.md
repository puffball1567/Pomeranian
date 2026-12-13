# Native C++ operator bindings

Reviewed catalogs and Clang discovery can import public C++ member operators
under ordinary Pomeranian names. The native header needs no forwarding functions:

```ts
import cpp { Create, Add, Read, Valid } from "operators";

function result(): int64 {
  const first = Create(uint64(20));
  const second = Create(uint64(22));
  const total = Add(first, second);
  return Valid(total) ? int64(Read(total)) : -1;
}
```

`Add` selects `Number::operator+(const Number&) const & noexcept` and returns an
automatically owned native result. `Valid` selects an explicit `operator bool`.
See the [source](../examples/native-operators/main.kirsrc),
[native header](../examples/native-operators/number.hpp) and
[discovery selections](../examples/native-operators/selections.json).

## Names and exact signatures

A method catalog uses `"symbol": "operator+"` with the existing `method` or
`const-method` operation. Discovery uses the qualified declaration name, such as
`"symbol": "native_operators::Number::operator+"`. Overloaded declarations
require a signature selector, including argument passing modes and receiver
category where needed. Constructor selectors continue using the class name.

Canonical names cover arithmetic, bitwise, shifts, comparisons, assignment and
compound assignment, prefix/postfix increment/decrement, `operator()`,
`operator[]`, comma, logical-and/or and explicit `operator bool`. Availability
still depends on the accepted native signature: scalar, enum, owner or void
results, existing native owner arguments and scalar value/const-reference
snapshots. A C++ `operator+=` returning `T&` can use an explicit
[receiver-reference discard projection](cpp-native-reference-results.md) under
a void source signature. Escaping native reference values remain separate work.
Pointer results, arbitrary conversion type text, allocation/deallocation and
three-way comparison operators remain outside this profile.

Only complete canonical spellings are accepted. Source-code fragments, appended
specializations and qualified member catalog symbols reject. Structured template
arguments select concrete operator specializations, for example `operator()`
with `"templateArguments": ["u64"]`. Discovery of arbitrary operator templates
remains separate work. Scalar conversion names also cover all eight fixed-width integers, float and double; see [the conversion contract](cpp-native-scalar-conversions.md).
The ordinary native class/type/free-function symbol rules are unchanged.

The emitted adapter uses an exact member-pointer cast, for example:

```cpp
using native_method = Number (Number::*)(const Number&) const & noexcept;
auto method = static_cast<native_method>(&Number::operator+);
```

The actual generated wrapper uses qualified native names and the existing inline
owner result constructor. Native C++ checks the full return/parameter types,
constness, reference qualifier, accessibility, deletion and exception
specification. Discovery additionally rejects explicitly deleted declarations
before producing a catalog. Selecting a synthesized C++20 `!=` that has no
actual member declaration rejects; binding a declared `==` does not invent a
native `operator!=` function.

## Inherited member operators

A selection such as `"symbol": "sdk::Owner::operator[]"` can name an
operator inherited by the derived owner. The member pointer keeps the
declaring class and Clang checks that the derived receiver reaches an
accessible, unambiguous base subobject. An explicitly selected overload
keeps its argument types and receiver qualifiers.

Class `using` declarations can expose operators from a chosen base or make
a protected operator public. Derived overloads hide base declarations
under the same lookup rules as ordinary methods. A class's implicit
assignment declarations also hide base assignment operators; write
`using Base::operator=;` to expose an applicable base overload. Implicit
copy and move assignment continue to participate in native ownership
handling.

[Example project](../internal/cppfrontendtest/testdata/native_inherited_operators/pomeranian.json)
and [verification](verification/native-inherited-operators.md).

## Lifetime and source behavior

Existing receiver and argument contracts apply: readonly lvalue methods borrow,
mutable lvalue methods require writable bindings, and rvalue-qualified methods
consume their source owner. Borrowed arguments cannot overlap a mutable or
consuming argument incompatibly. Helper functions infer these same modes.
Owner results retain native type identity, direct prvalue construction and
automatic destruction. No operator registry, reference counter or new allocator
is added. Bodies may allocate according to their real native implementation.
Existing consuming helper/wrapper boundaries can move native objects; explicit
operator naming does not erase those boundaries.

Imports are named function calls. `Call(a, x)` invokes `operator()` and `Index(a,
i)` invokes `operator[]`; this does not enable `a(x)` or `a[i]` on native owners.
Similarly, explicitly importing `operator&&` or `operator||` creates ordinary
eager calls, not source short-circuit operators. Existing source value-class
operators remain a separate syntax/lowering path. Native infix/ADL lookup, arbitrary conversions and reference results remain
separate work.
Addressable ordinary free operators now have a separate
[named import path](cpp-native-free-operators.md); general ADL/infix lookup remains
outside it.

Trusted effect/non-retention contracts and fresh Koichiro gates remain mandatory.
A declaration match is not an implementation safety proof. The example's native
header is checked separately before generated applications are compiled.

## Generate the example

After the native header has passed the configured Koichiro check, generate a
catalog with the public binding tool:

```sh
go run -buildvcs=false ./tools/pomeranian-bindings \
  -plan examples/native-operators/selections.json \
  -I examples/native-operators > build/native-operators.json
go run -buildvcs=false ./tools/pomec \
  -frontend <path-to-checked-frontend> \
  -cpp-bindings build/native-operators.json -executable \
  examples/native-operators/main.kirsrc > build/native-operators.cpp
```

Create `build` first. Check the generated C++ with Koichiro, then compile it with a
compatible C++20 toolchain and `-I examples/native-operators`.
See [executed verification](verification/native-operators.md).
