# Native C++ unions

Declare a native union with named fixed-width integers, `float32`, `float64`,
booleans or [scoped C++ enums](cpp-native-enums.md#native-aggregate-members).
Use ordinary member assignment and reads. Floating-point and enum members
require the hosted profile, including for layout queries.

```ts
type Payload = union {
  errorCode: int16;
  timestamp: uint64;
};

function result(): uint64 {
  let payload: Payload = {errorCode: -1};
  payload.timestamp = 42;
  return payload.timestamp;
}
```

The generated C++ declares a native `union` with those members. The
assignment activates `timestamp` in the same storage. The compiler
checks which member is active, and `sizeOf<Payload>()` and
`alignOf<Payload>()` query the native representation. `offsetOf<Payload>(timestamp)`
uses C++ `offsetof` on the named member. There is no
discriminator in the object. [C++ union lifetime rules](https://eel.is/c%2B%2Bdraft/class.union)

Declaration order is preserved. The supported local initialization forms
follow C++20 for these scalar unions.

| Pomeranian | C++ equivalent | Active member immediately after declaration |
| --- | --- | --- |
| `let p: Payload;` | `Payload p;` | None until the first member assignment |
| `let p: Payload = {};` | `Payload p{};` | The first declared member, value-initialized |
| `let p: Payload = {timestamp: 42};` | `Payload p{.timestamp = 42};` | The explicitly named member |

An immutable `const` union requires an initializer.
[C++20 aggregate initialization](https://timsong-cpp.github.io/cppwp/n4861/dcl.init.aggr)

The backend emits a scalar zero assignment for empty braces. A named
initializer writes directly to the selected scalar member. These
assignments start the member's lifetime and
keep unoptimized freestanding objects independent of a padding-clearing
`memset`.

## Explicit alignment

Use `alignas(...)` on a union or on a named member. The clause accepts a
numeric constant or `alignOf<T>()`. Multiple clauses use the strongest
nonzero request. The target rejects requests that weaken the union's
or member's natural alignment.

```ts
export type Payload = union alignas(32) {
  errorCode: int16 alignas(8)
  timestamp: uint64
}

type Packet = struct alignas(alignOf<Payload>()) { marker: uint16 }
```

An aligned union still places all members at byte offset zero. Source
modules can share a union type using `export type` and `import type`.
The active-member checks apply to local values of an imported type.
The freestanding profile applies its caps to any alignment provider.
[Alignment verification](verification/native-union-alignment.md)

Pomeranian verifies active members for local unions. After an `if` or
`switch`, a member read requires the same active member on every path
that reaches the next statement. A write to another member or a copy
from another local can change the active member. The `switch` selector
uses the facts from before any case runs. A read before the first write
in a case requires agreement between direct dispatch and fallthrough.
Koichiro then checks the generated C++ before the native compiler runs. The
freestanding profile counts an accepted union as one storage slot under
`-freestanding-max-record-fields`.

The current interface covers local unions and simple named member assignment.
Foreign C++ union imports, public union ABI and nontrivial members remain open.
[Verification record](verification/native-unions.md)

## Copying a local union

Initialize a local from another local, or assign it to a mutable local of
the same union type. The copy takes the source's active member and its value.

```ts
let current: Payload = { timestamp: 42 }
const saved = current
current.errorCode = -7
let next: Payload
next = saved
```

The compiler requires a proven active member at the copy site. When an
`if` can leave the source with different active members, assign a known
member before copying it. The generated C++ copies the proven scalar member
directly, including for unions with explicit alignment.
[Copy verification](verification/native-union-copy.md)

## Floating-point members

```ts
type Sample = union { transfer: float32; precise: float64 }

function result(): float64 {
  let sample: Sample = { precise: 0.5 }
  while (sample.precise < 2.0) {
    sample.precise = sample.precise + 0.5
  }
  const snapshot = sample
  return snapshot.precise
}
```

Reading a different member still requires activating it first. To read the bit
representation, apply `bitCast` to the active scalar value.
[Floating-point and control-flow verification](verification/native-union-regions-and-floats.md)

## Joining switch cases

```ts
type Payload = union { ticks: uint64; ready: boolean }

function ticksFor(key: uint64): uint64 {
  let payload: Payload = { ready: false }
  switch (key) {
    case 0:
      payload.ticks = 12
      break
    default:
      payload.ticks = 30
  }
  const saved = payload
  return saved.ticks
}
```

The compiler checks explicit `break` and ordinary case completion. A
`return`, `throw`, or loop `continue` leaves the switch without reaching
the following statement. A switch without `default` also accounts for an
unmatched selector, which leaves the incoming member unchanged.
[Switch verification](verification/native-union-switch-joins.md)

## Joining exception paths

```ts
type Payload = union { ticks: uint64; ready: boolean }

function ticksFor(fail: boolean): uint64 {
  let payload: Payload = { ready: false }
  try {
    payload.ticks = 12
    if (fail) { throw 3 }
    payload.ticks = 30
  } catch (code) {
    payload.ticks = payload.ticks + uint64(code)
  }
  return payload.ticks
}
```

The protected body begins with the incoming member facts. A handler read
must agree across all source throws and calls that can transfer control to
that handler. The compiler uses the facts at each throw site, including
before a throwing call has completed. A rethrow uses the member facts at
the rethrow site. After `try`/`catch`, only paths that can continue contribute
to the member check. The integer freestanding profile excludes source errors.
[Exception verification](verification/native-union-exception-joins.md)

## Joining loop iterations

```ts
type Payload = union { ticks: uint64; ready: boolean }

function countTo(limit: uint64): uint64 {
  let payload: Payload = { ticks: 0 }
  while (payload.ticks < limit) {
    const next = payload.ticks + 1
    payload.ready = true
    payload.ticks = next
  }
  return payload.ticks
}
```

A read at the loop condition must agree on the first entry and every
backedge, including `continue`. A body can switch members and restore the
one the condition reads before the next iteration. A `break` contributes
its own state to reads after the loop. A condition that can be false also
contributes a possible exit before the first iteration and after later
iterations. A literal `while (true)` has no false-condition exit. The same
analysis applies to `for` and `do`/`while`. A `for` update sees the members
active after normal body completion and all `continue` paths targeting the
loop. Its writes affect the next condition check. A `break` skips the
update. The analysis tracks active members independently of scalar predicates.
[Loop verification](verification/native-union-loop-joins.md)

## Updating an active member

```ts
type Payload = union { ticks: uint64; ready: boolean }

function recordTick(): uint64 {
  let payload: Payload = { ticks: 2 }
  payload.ticks += 3
  ++payload.ticks
  return payload.ticks
}
```

Numeric members support statement-form compound arithmetic and prefix or
postfix `++` and `--`. Integer members also support bitwise and shift
updates. Boolean members can use short-circuit `&&=` and `||=`. These forms
read the existing value and require a proven active member on a mutable
local. Use `=` to activate a different member. Numeric updates follow the
same fixed-width arithmetic and conversion rules as standalone expressions.
[Member update verification](verification/native-union-updates.md)
