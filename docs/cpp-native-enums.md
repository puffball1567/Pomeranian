# Native C++ enums

Pomeranian preserves C++ `enum class` and [fixed-base unscoped enums](#unscoped-enums) through source checking, KIR
and C++ emission. It keeps the native type instead of replacing it with an
integer alias. Explicit catalogs and selected Clang declaration discovery use
the same native-enum profile. Source `enum` declarations remain future work.

The [bit algorithms](#representation-bit-algorithms) below operate directly on
these enum values while preserving their nominal result types.

```cpp
// modes.hpp
#pragma once
#include <cstdint>
namespace app {
enum class Mode : std::uint8_t { Idle = 0, Ready = 42 };
inline Mode echo(Mode value) noexcept { return value; }
}
```

Register `modes.hpp` and namespace `app` as `modes` in the
[project's native headers](cpp-header-discovery.md#automatic-scoped-enum-imports).
Then import `Mode` by name:

```ts
import cpp { Mode, echo } from "modes";

function result(): uint8 {
  const ready = Mode.Ready;
  return enumValue(echo(ready));
}
```

`Mode.Ready` has type `Mode` and emits the C++ enumerator expression
`::app::Mode::Ready`. Source type aliases and namespace imports can use
the same member syntax. Use `staticAssert` to check an enumerator's
numeric representation or compare two names with the same value at C++
compile time. A module constant can hold `Mode.Ready` directly. Place
comparisons or numeric conversions that use these constants inside a
function or a `staticAssert`, where C++ evaluates the enumerator values.
[Verification results](verification/native-enum-member-values.md)

C++ headers can also expose an enum through a namespace `using` declaration.
This includes aliases declared by C++ `using` and `typedef`, and chains of
namespace re-exports of those aliases.
Imports through different registered headers can share an enum type. Clang
must locate the same definition and agree on the underlying type and ordered
enumerator values in each header. This also applies to enum parameters and
results of automatically imported functions. Dependency reports keep the
original header names. [Example](../internal/cppfrontendtest/testdata/automatic_enum_headers/main.pome)

A header can expose a scoped enum with a forward declaration. A program can
use the type and its fixed integer representation through that header. When an
import from another header provides the unique definition linked to that
declaration, the forward-declared type also exposes the defined enumerators.
[Forward declaration example](../internal/cppfrontendtest/testdata/automatic_enum_forward/main.pome)

For an explicit binding, declare the header, qualified C++ name and integer
representation in a source module and re-export the alias:

```ts
// modes.pome
export type Mode = CppEnum<"modes.hpp", "app::Mode", uint8>;
```

The caller can then use `import type { Mode } from "./modes.pome"`.

`enumValue(value)` returns the enum's exact underlying integer type.
`enumFromValue<Mode>(value)` accepts that exact type and returns `Mode`.
For scoped enums, implicit integer conversions, comparisons between different enum types,
and direct enum arithmetic or bit operations reject. Integer operations can be
performed explicitly on `enumValue` results before reconstructing the enum.

All eight fixed integer widths are supported. Every value of the underlying
type is representable, including values without a named enumerator; conversion
does not implement a membership check. This follows the fixed-underlying scoped
C++ enum model. It introduces no JavaScript coercion or reverse-mapping object.

## Unscoped enums

A named C++ declaration such as `enum State : std::int8_t { Failed = -128, Idle = 0, Ready = 42 };`
can be imported by name. The spelling of a member is the same as for a scoped enum.

```ts
import cpp { State, readState } from "device";

function status(): int32_t {
  const state = readState();
  const code: int32_t = state;
  switch (state) {
    case State.Failed: return -1;
    case 0: return 0;
    default: return code;
  }
}
```

Here `state` retains the C++ type returned by `readState()`. Initializers,
assignments, returns, field and element writes and by-value arguments convert
an unscoped value implicitly, as C++ copy-initialization does
([conv.prom]/4, [conv.integral], [conv.fpint], [conv.bool]). The target can be
any fixed-width integer, `float`, `double` or `bool`; narrowing to a smaller
integer keeps the low-order bits. Overload resolution ranks these conversions
as C++ does ([over.ics.rank]/4.2):

1. an exact enum match;
2. a promotion to the fixed underlying type;
3. a promotion to the promoted underlying type (`int32_t` for 8- and 16-bit bases);
4. every other integral, floating-integral or boolean conversion, all of equal rank.

For example, `State` with an `int8_t` base selects `f(int32_t)` over
`f(double)`, but `f(int64_t)` and `f(double)` together are ambiguous.
`sin(state)` is rejected because `<cmath>` adds overloads only for integer
arguments, and a conversion to each floating overload would be ambiguous.
Both `state as int32_t` and `int32_t(state)` request an explicit
conversion. A condition tests for a nonzero value. As in C++, integers never
convert implicitly to an enum. Integer-to-enum construction
still requires `enumFromValue` with the exact underlying type.

Unscoped values can participate directly in built-in integer arithmetic, bit
operations and comparisons. For example, if `State.Failed` is -128 and
`State.Ready` is 42, the following expressions use 32-bit signed arithmetic.

```ts
const magnitude: int32_t = -State.Failed;          // 128
const total: int32_t = State.Failed + State.Ready; // -86
const bits: int32_t = State.Ready << uint64_t(4);  // 672
const active: bool = State.Ready == 42;           // true
```

The shift count does not determine the result type. Comparisons between
members of the same enum preserve their identity. Arithmetic on two different
enum types and arithmetic on scoped enums require explicit extraction with
`enumValue`. Built-in integer lowering does not select custom C++ operator
overloads. See the [operator verification](verification/integer-promotions.md).

A switch promotes 8- and 16-bit bases to signed 32-bit integers. Wider bases
keep their width and signedness. Case expressions may name an enumerator
with a matching promoted type or supply a representable integer constant.
The ordinary runtime label evaluation order still applies.

For a manual type binding, use
`type State = CppUnscopedEnum<"device.hpp", "device::State", int8_t>;`.
Automatic imports discover the base from the header. See the
[complete example and C++ reference](../internal/cppfrontendtest/testdata/unscoped_enums)
and [verification results](verification/unscoped-enums.md).

## Native aggregate members

Use the enum alias as a native struct field, a fixed array element within
a native struct, or a named member of a local native union.

```ts
import cpp { Mode } from "modes";

type Packet = struct { current: Mode; history: Mode[3]; };
type Status = union { mode: Mode; sequence: uint64; };

function result(): uint8 {
  const ready = Mode.Ready;
  let packet: Packet = { current: ready, history: [ready] };
  packet.history[2] = packet.current;
  let status: Status = { sequence: 1 };
  status.mode = packet.history[2];
  return enumValue(status.mode);
}
```

The C++ members have the declared `app::Mode` type. Missing array elements
are value-initialized to the enum's zero representation. Array indices are
checked, and selecting a union member for reading requires that member to be
proven active. Assignments require the same enum identity. Layout queries and
`alignas(alignOf<Mode>())` use the native header and target alignment.
[Verification results](verification/native-enum-aggregates.md)

## Catalog entries

Use `kir.NativeEnumType(header, symbol, underlying)` when generating a catalog in
Go. Its canonical type string for the example is:

```text
cpp-enum:{"header":"modes.hpp","symbol":"app::Mode","underlying":"u8"}
```

Native free/static value functions use this type in their ordinary
parameter/result fields. Native class constructors accept these enum values,
and const/mutable methods can accept and return them through the existing
move-only owner profile.
By-value parameters and call-scoped `const-ref` snapshots retain the existing
trusted nonthrowing contracts. A `const-ref` call requires `noEscape: true`.

Named enumerators use a zero-argument catalog function with
`resultPassing: "enum-member"`:

```json
{
  "name": "Ready",
  "parameters": [],
  "result": "cpp-enum:{\"header\":\"modes.hpp\",\"symbol\":\"app::Mode\",\"underlying\":\"u8\"}",
  "contract": {
    "header": "modes.hpp",
    "symbol": "app::Mode::Ready",
    "resultPassing": "enum-member",
    "effects": "pure",
    "noThrow": true,
    "safety": "trusted",
    "trustReason": "Reviewed named scoped enum member."
  }
}
```

The adapter returns the named C++ enumerator and checks its exact enum type.
It does not call the enumerator as a function. This mode cannot combine with
arguments, object operations, templates or additional marshalling modes.
An ordinary `Echo` binding instead selects `app::echo`, takes one enum parameter,
returns the same enum type and leaves `resultPassing` empty.

## Declaration discovery

`pomeranian-bindings` can derive these entries from the header. Select an enumerator
with `kind: "enum-member"`; ordinary function selections omit `kind`:

```json
{
  "version": 1,
  "library": "modes",
  "header": "modes.hpp",
  "functions": [
    {
      "name": "Ready", "symbol": "app::Mode::Ready", "kind": "enum-member",
      "trustReason": "Reviewed named scoped mode enumerator."
    },
    {
      "name": "Echo", "symbol": "app::echo", "effects": "pure",
      "trustReason": "Reviewed nonthrowing mode copy without side effects."
    }
  ]
}
```

The enum's canonical native identity and exact target integer representation
come from Clang. Enumerators are emitted as native expressions; the importer
does not evaluate or truncate their numeric values in Go. Duplicate-valued
enumerators, negative values and uint64 maxima retain native semantics.
Selected `enum class` and `enum struct` declarations, named namespace/global
types, public enums nested in supported classes, and aliases are supported.
Default scoped representations are accepted only when they match
one of the target's eight exact fixed integer types. `char`, `char16_t`, `bool`
and other distinct underlying types do not become fixed integers by width alone.

### Inherited scoped enums

A registered header can set its `namespace` to a derived class or a public
class alias, for example `"namespace": "sdk::Handle"`. Then
`import cpp { Mode } from "modes";` can import a public base enum visible as
`sdk::Handle::Mode`. A reviewed enumerator selection can use
`"symbol": "sdk::Handle::Mode::Ready"`.

Clang follows C++ name hiding, access and class `using` declarations. If
distinct base declarations compete, a `using Base::Mode;` can select one.
The catalog keeps the original enum identity so base and derived names
interoperate in calls, assignments and switch labels. The declaring enum
must be public because the generated C++ refers to that declaration.

[Example project](../internal/cppfrontendtest/testdata/native_inherited_enums/pomeranian.json)
and [verification](verification/native-inherited-enums.md).

### Function signatures

Enum-valued free and public static functions support value and nonescaping
`const-ref` arguments. The latter still requires `noEscape: true`. Overloads
still require an explicit canonical signature and, when necessary,
`parameterPassing`. Native constructors and instance methods use the same exact
enum identities and value/const-reference modes. Owner operations retain their
explicit `noEscape: true`, stateful, nonthrowing contracts. Const and mutable
receivers retain their separate borrow/exclusive-borrow rules; enum support
does not permit copying an owner or using it after transfer.

An unambiguous free function exposed by a namespace alias or a namespace
`using` declaration can be imported on its own. Clang resolves the address's
function type and reports the underlying public enum for a result or
parameter written through a typedef or inherited class name. The importer
preserves nonescaping const references and the exact declaration identity,
even when the public namespace contains another type with the same name.

[Function-only example](../internal/cppfrontendtest/testdata/native_enum_signatures/pomeranian.json)
and [verification](verification/native-enum-signatures.md).

For a re-exported overload with an inherited enum or a typedef in its
signature, supply the canonical KIR parameter and result types and an
explicit `parameterPassing` mode for each parameter. The supported probe
covers scalar and scoped-enum values, const-reference parameters and
`void` results. Clang uses the exact function pointer type to identify
the declaration. Binding validation then checks that the same declaration
is nonthrowing. The value and const-reference forms can be exposed under
different Pomeranian names.

[Overload project](../internal/cppfrontendtest/testdata/native_enum_overloads/pomeranian.json)
and [verification](verification/native-enum-overloads.md).

Member selections cannot specify a signature, borrow promise or stateful
effects. Their generated adapters are pure and nonthrowing. A missing/private
member, unsupported enum, ambiguous function or failed native signature/type
guard rejects the entire plan without a partial catalog. Declaration discovery
does not infer safe ownership, non-retention or purity for ordinary functions.

```sh
go run -buildvcs=false ./tools/pomeranian-bindings \
  -plan examples/native-enums/selections.json \
  -I examples/native-enums > bindings.json
```

The resulting catalog can replace the example's handwritten catalog. The
[discovery verification report](verification/enum-discovery.md) records the
executed comparison and memory checks.

## Native objects and switches

The [native enum object example](../examples/native-enum-objects/main.kirsrc)
constructs a C++ device with an enum argument, changes its mode and switches on
an enum returned by its const method. Its native class remains automatically
owned; callers do not release it manually.

```ts
function status(device: Device): int64 {
  switch (Read(device)) {
    case Ready(): return 42
    default: return 0
  }
}
```

The subject is evaluated once into a typed snapshot. Case expressions are
evaluated in source order until a match, with the existing runtime-label switch
semantics. A default is selected only if no explicit label matches. Fallthrough
executes the next body without evaluating its label; `break`, loop `continue`
and braced case cleanup retain their normal behavior. Empty switches still
evaluate their subject. Scoped subjects reject integer labels and labels of a different enum type.

All representable underlying values remain valid, including unnamed values.
Listing every named member does not establish exhaustiveness: an otherwise
returning function still needs a default or a return after the switch.
Runtime labels may have duplicate values; the first matching label wins, as in
the existing source switch profile. This is not a new C++ constant-case-label
or enum-exhaustiveness checker.

See the [class/switch verification report](verification/enum-operations.md) for
the eight-width comparison corpus, ownership cleanup and compiler memory checks.

## Representation and safety

C++ compilation checks that the selected symbol is an enum, its actual
underlying type equals the declared fixed integer type, and its scope
matches the binding. For unscoped enums the generated code also checks
direct list initialization from an integer, which requires a fixed base.
Discovery rejects unscoped declarations without an explicit base because
an arbitrary integer of the storage width may fall outside the enum range.

The initial comparison profile requires ordinary enum comparisons. ADL-provided
comparison operators, including C++20 three-way operators and rewritten
comparisons, reject during native semantic checking. They must not silently
introduce an unreviewed native call into a source comparison. General operator
binding contracts remain separate work.

Copies, assignments, comparisons, fixed-array/record snapshots and fixed-array
iteration retain enum identity. `sizeOf` and `alignOf` use the real native type.
Source functions can pass enum values across module imports with inferred types.
[Source type publication](cpp-native-type-modules.md) additionally shares enum
aliases and supported enum array/record/callback aliases across named imports,
type namespaces and re-exports while preserving native identity.

[Owning enum containers](cpp-enum-containers.md) also admit enum leaves in
`Array<T>` elements and Map values, recursively copyable records and nested
containers. Checked failures, independent value copies, snapshot iteration and
exact enum identity retain their existing semantics. [Enum ordering](cpp-enum-ordering.md) also supports default fixed/dynamic sorting,
stable enum-valued keys and ordered generics, including `clamp` and `inRange`.
[Native enum Map keys](cpp-enum-map-keys.md) use explicit underlying-integer
hash/equality policies. Resource-bearing payloads remain excluded.

Enum adapters add no owner allocation, reference counter, manual release or
user-written lifetime annotations. Native headers remain in the hosted profile
until their freestanding dependencies are audited. Native enum types are private
implementation values: publish explicit scalar representations through C/C++
library APIs. Source enum definitions, enums without a fixed base, arbitrary header discovery, public native-enum ABI, and unconstrained or
resource-bearing generic/callback/container combinations remain outside this
profile.

The [runnable example](../examples/native-enums/main.kirsrc) includes its
[native header](../examples/native-enums/modes.hpp) and
[reviewed catalog](../examples/native-enums/bindings.json).

See [verification](verification/native-enums.md) for the handwritten Go corpus,
native/compiler memory checks and progress accounting.

## Typed bit flags

| API | Result | Bit meaning |
| --- | --- | --- |
| `enumOr(value, mask)` | Same enum | Set the mask's bits |
| `enumAnd(value, mask)` | Same enum | Retain only shared bits |
| `enumXor(value, mask)` | Same enum | Toggle the mask's bits |
| `enumNot(value)` | Same enum | Invert every bit of the fixed underlying width |
| `enumWithout(value, mask)` | Same enum | Clear the mask's bits |
| `enumHasAll(value, mask)` | `boolean` | All mask bits are set; a zero mask returns true |
| `enumHasAny(value, mask)` | `boolean` | At least one mask bit is set; a zero mask returns false |

Both operands must have the same concrete nominal enum type, including its
header, qualified symbol and representation. An integer or a different enum is
rejected even when its underlying width matches. The APIs accept unnamed bit
patterns under the existing fixed-underlying enum policy. They do not validate
whether an enum's members were intended as flags.

```ts
type Access = CppEnum<"permissions.hpp", "app::Access", uint8>;

function canRead(): boolean {
  const read = enumFromValue<Access>(uint8(1));
  const write = enumFromValue<Access>(uint8(2));
  const permissions = enumOr(read, write);
  return enumHasAll(enumWithout(permissions, write), read);
}
```

These explicit APIs use unsigned underlying bits and reconstruct the exact
signed/unsigned representation. They do not invoke header-defined bitwise
operators. Existing direct enum `|`, `&`, `^`, `~` syntax remains rejected;
calling a native custom operator requires its own binding contract. Integer
promotions never widen the observable enum result.

Each operand is evaluated once, left to right, in an independent stage. Finished
temporary borrows end between stages; an owner consumed by an earlier operand
cannot be read later. Enclosing expressions retain their alias restrictions.
The scalar operations allocate no result storage and preserve the existing
hosted native-enum profile and public ABI restrictions. Enum results compose
with checked containers, record fields, named callbacks and source modules.
Generic functions still require operations valid for their declared constraints;
these APIs require a concrete enum identity.

See the [source example](../examples/native-enum-flags.kirsrc), its
[C++ header](../examples/native-enum-flags.hpp) and the
[verification report](verification/native-enum-flags.md).

## Managed enum storage

A concrete native enum is also a payload for `Box<E>`, its lexical read-only
`Ref<E>`, and move-only `Array<Box<E>>`. The existing inferred read/mutable
borrow and consume modes apply; no release or explicit move annotation is
required. Copies returned by `boxRead`, checked `refRead` and owner-array reads
retain the full nominal enum type and bit pattern.

```ts
type Mode = CppEnum<"modes.hpp", "app::Mode", uint8>;

function update(value: Box<Mode>, mask: Mode): void {
  boxWrite(value, enumOr(boxRead(value), mask));
}
```

A live observer prevents writes, replacement and transfer of its owner until
its lexical scope ends. References cannot escape through returns, captures or
containers. A null `Ref<E>` reads as `{ok: false, value: E(0)}` under the existing
fixed-underlying enum policy; zero need not be a named enumerator.

Existing owner-array operations keep their ordinary storage contracts: deep
clones create new Boxes, snapshots copy enum values, sorting/compaction move
original handles, and extraction returns independent payloads or owner arrays.
Native headers and comparison guards remain present even for otherwise-unused
Box/Ref/array signatures. Different enum identities and integers cannot replace
one another as stored payloads.

Aggregate Box payloads, public owner/reference ABI and source enum declarations
retain their existing restrictions. See the
[example](../examples/enum-owners.kirsrc) and
[verification report](verification/enum-owners.md).

## Shared and bounded enum storage

`SharedBox<E>` and `WeakBox<E>` retain the enum's complete identity and bit
pattern. Strong copies keep an immutable payload alive; weak copies retain only
control-block identity. `sharedRead` / `weakRead` return copied `{ok, value}`
snapshots, with a typed zero on absence or expiration. Parameter rebinding uses
an independent strong copy. Weak expiration does not invalidate an earlier
payload snapshot. These explicit sharing types have ordinary reference-count
costs; regular values and unique Boxes acquire no such cost.

`BoundedBox<E>` / `tryBox` use the existing build-configured `boxSlots` pool.
All enum representations and primitive bounded payloads share the artifact's
slot quota. Exhaustion returns an absent owner, checked reads return a typed
zero, and checked writes report failure without touching storage. Moves transfer
slots, and scope exit, consuming calls, replacement and handled unwinding release
them automatically. Assignment evaluates its new allocation before releasing
the previous owner. Reusing a slot for a different enum representation preserves
the exact new value; no heap allocation or reference counter is added.

Native headers still require the hosted profile, even for a bounded enum.
`boxSlots` does not constrain shared allocations. Owner aggregates, nested
shared/bounded payloads, raw references into these handles and public handle ABI
remain unsupported. Different enum identities and their underlying integers
cannot be substituted. See the [example](../examples/enum-lifetimes.kirsrc) and
[verification report](verification/enum-lifetimes.md).

## Representation bit algorithms

Thirteen bit APIs accept a concrete scoped native enum. They interpret
the complete underlying representation as unsigned bits, including for signed
enums. Counts and predicates return ordinary scalar values; transforms preserve
the original enum's header, symbol and underlying type.

| API | Enum result / behavior |
| --- | --- |
| `popcount(value)` | `int64` number of set bits. |
| `countLeadingZeros(value)` | `int64` leading zeros within the enum width; zero returns that width. |
| `countTrailingZeros(value)` | `int64` trailing zeros within the enum width; zero returns that width. |
| `countLeadingOnes(value)` | `int64` consecutive set bits starting at the most significant bit of the representation. |
| `countTrailingOnes(value)` | `int64` consecutive set bits starting at the least significant bit of the representation. |
| `bitWidth(value)` | `int64` occupied bit width; zero returns zero. |
| `bitFloor(value)` | Same enum, containing the highest set bit; zero returns typed zero. |
| `hasSingleBit(value)` | `boolean` indicating exactly one set bit. |
| `rotateLeft(value, count)` / `rotateRight(value, count)` | Same enum, rotated at its exact width. All fixed integer count types are accepted; signed negative counts reverse direction. |
| `reverseBits(value)` | Same enum with the full representation's bits reversed. |
| `reverseBytes(value)` | Same enum with the representation's byte order reversed; one-byte enums are unchanged. |
| `tryBitCeil(value)` | `{ok: boolean, value: E}`. Zero/one produce one; overflow produces `ok: false` and typed zero. |

For example, an int8-backed enum with representation `0x80` has one set bit and
its checked ceiling succeeds with the same `0x80` pattern. The pattern `0x81`
has no representable unsigned 8-bit ceiling: `tryBitCeil` returns an absent zero.
Numeric ordering of signed enumerators is separate from these bit algorithms.

Each reached operand evaluates once, in source order. Rotation normalizes its
count before narrowing, including int64 minimum and uint64 maximum. Integer
kernels operate on unsigned representations and reconstruct signed enum bits
with `bit_cast`; native enum operator overloads are not used. These operations
add no allocation or reference-count runtime. User-supplied operand factories
retain their own costs and ownership contracts.

`bitCeil(enum)` is rejected with a diagnostic directing callers to `tryBitCeil`,
so this addition introduces no overflow termination path. Enum alignment
operations, implicit integer conversion, mixed enum identities and generic
parameters without a concrete enum representation remain unsupported. Plain
signed integers do not gain access to unsigned-only bit APIs. Source enum
declarations and public native-enum ABI remain separate work.

See the [example](../examples/enum-bits.kirsrc) and
[executed verification](verification/enum-bits.md).
