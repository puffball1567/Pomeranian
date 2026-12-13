# Native scalar conversion operators

Public C++ conversion members can be imported under ordinary Pomeranian names:

```ts
import cpp { Create, ToU64 } from "conversions";

function result(): int64 {
  const value = Create(uint64(42));
  return int64(ToU64(value));
}
```

`ToU64` selects the actual native `operator std::uint64_t() const & noexcept`.
No forwarding function is required in the native header. The
[public source](../examples/native-scalar-conversions/main.kirsrc),
[header](../examples/native-scalar-conversions/number.hpp) and
[discovery plan](../examples/native-scalar-conversions/selections.json) include
readonly, mutable and consuming receiver selections.

## Exact target types

| Catalog member name | KIR result | Source result |
| --- | --- | --- |
| `operator bool` | `bool` | `boolean` |
| `operator std::int8_t` / `operator std::uint8_t` | `i8` / `u8` | `int8` / `uint8` |
| `operator std::int16_t` / `operator std::uint16_t` | `i16` / `u16` | `int16` / `uint16` |
| `operator std::int32_t` / `operator std::uint32_t` | `i32` / `u32` | `int32` / `uint32` |
| `operator std::int64_t` / `operator std::uint64_t` | `i64` / `u64` | `int64` / `uint64` |
| `operator float` / `operator double` | `f32` / `f64` | `float32` / `float64` |

A catalog uses these unqualified member spellings with the existing `method`
or `const-method` operation. It supplies exactly one receiver parameter, the
matching result and no explicit template arguments. Other parameter, result or
template shapes reject in KIR, including malformed legacy bool conversions.
Ordinary native methods/operators retain their own signature rules.

A discovery selector may qualify the member with a public class or class alias:

```json
{
  "name": "ToU64",
  "symbol": "scalar_conversions::Alias::operator std::uint64_t",
  "noEscape": true,
  "trustReason": "Reviewed nonthrowing scalar conversion retains no receiver.",
  "signature": {
    "parameters": [],
    "result": "u64",
    "receiver": "const",
    "receiverQualifier": "&"
  }
}
```

Clang can report an underlying fundamental spelling such as `unsigned long`
for a typedef-named conversion. Discovery matches its result against the same
target probes used for ordinary signatures, then emits the canonical scalar
name. It does not assume a fixed width for `long` across targets or accept a
different native type merely because its width happens to match. Namespace
separators in `std::uint64_t` are kept inside the conversion target, not treated
as part of the receiver class. Public class aliases retain access checks.

The adapter still uses an exact member-pointer cast. Native C++ checks result
identity, receiver constness, reference qualification, accessibility, deletion
and `noexcept`. Discovery rejects private/deleted/throwing declarations before
returning a usable catalog. Overloaded receiver forms require signature selection.

Live discovery evaluates `noexcept(condition)` through the exact pointer
check under the supplied target and preprocessor definitions. A different
receiver overload with a nonthrowing specification cannot satisfy the check.
Use the same `-D` definitions for discovery and build.
[Computed conversion verification](verification/computed-conversion-noexcept-discovery.md)

## Inherited conversion operators

Select the conversion on the derived class or its public alias. For example,
`"symbol": "sdk::Handle::operator std::uint64_t"` selects the named
`uint64` conversion on the derived receiver, even when the operator was
declared on a different class. A directly declared conversion hides inherited
conversions to that same type. Other target types remain independently
selectable, including conversions declared in separate bases.

A public `using Base::operator bool;` can expose a protected conversion.
The generated adapter keeps the exact declaring-class member pointer
and checks that the receiver has an accessible, unambiguous base subobject.
Competing declarations to the same scalar target and repeated nonvirtual
base subobjects reject within this profile. A shared virtual base can
satisfy the receiver check.

[Example project](../internal/cppfrontendtest/testdata/native_inherited_conversions/pomeranian.json)
and [verification](verification/native-inherited-conversions.md).

## Ownership and safety

Readonly calls borrow; mutable calls require writable source bindings. Both
mutable and const `&&` selections consume the source owner, so subsequent use
rejects even when the native operator itself leaves its fields intact. Existing
helper inference, alias checks, automatic native destruction and selected
scalar public C++/C ABI wrappers remain in force. No new allocator, reference
count or manual source release API is introduced.

Imports are named calls, not implicit source coercions. A trusted declaration
contract is not an implementation safety proof: native fixtures and generated
programs still pass Koichiro before native compilation. Standard-library use can
bind the real operator directly; the executed matrix includes C++20
`std::chrono::month::operator unsigned()` through the canonical `u32` target,
without a custom native header or forwarding function.

Arbitrary type text, pointer/reference/enum/class conversion targets, volatile
receivers, `long double`, conversion-template selection and implicit source
conversions remain outside this profile. Existing native owner-result methods
and structured class/member templates are separate facilities.

See [executed verification](verification/native-scalar-conversions.md).
