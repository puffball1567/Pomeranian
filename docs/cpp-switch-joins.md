# Ownership in switch dispatch and case bodies

## Integral promotion

The subject undergoes integral promotion ([stmt.switch]/2 in [C++20](https://timsong-cpp.github.io/cppwp/n4861/stmt.switch)): a boolean or an
integer subject narrower than `int` is promoted to `int` (`int32_t` on the
supported data models). Wider fixed-width subjects retain their type. Each
constant case label is a converted constant expression of the promoted
type: its value must fit that type, and an operation with undefined
behavior in a label (for example `case 2147483647 + 1` or `case 1 / 0`) is
rejected. Duplicate checks use the converted value, so `true` and `1`
cannot both appear as labels in the same integral switch.

```ts
function classify(code: uint8_t): int64_t {
  switch (code) {
    case 256: return -1;
    case uint16_t(255): return 1;
    default: return 0;
  }
}
```

The first case is legal and never matches. It cannot wrap to zero.
This changes the earlier behavior that rejected constants outside the
original byte range. The conversion applies to the switch comparison,
leaving the stored value unchanged. Scoped enums retain their type identity.
See the [native comparison](verification/scalar-parity.md).

When every case label is a constant, the generated C++ is a `switch` on
the promoted subject with one `case` per label, `[[fallthrough]]` between
cases that fall through and `default` where the source places it. Such a
switch has the meaning of the same C++ `switch`. See the
[emission and comparison tests](verification/integer-promotions.md#c-rules-on-2026-12-27).

Switch bodies can transfer scalar Box, flat owning-record and bounded owners,
then reinitialize their bindings before later use. A subject expression can
also consume an owner. Reached case labels can transfer an owner into a call.

## Runtime labels

A case label that is not a constant expression is a Pomeranian extension;
C++ requires constant case labels ([stmt.switch]/2), so such a program is
not valid C++. Accepting it does not change the meaning of any switch whose
labels are all constants. A switch with at least one runtime label is
lowered to an ordered search instead of a C++ `switch`.

```ts
function take(value: Box<int64>): int64 {
  const moved = value
  return boxRead(moved)
}

function choose(key: int64): int64 {
  let value: Box<int64> = box(42)
  switch (key) {
    case 0: return boxRead(value)
    default: return -1
    case take(value): return 1
  }
}
```

For key 0, the first match skips the call and the box is available. For
key 42 the call consumes the box and the last case returns 1. For every
other key the call also consumes the box before control reaches `default`.
Reading `value` in that default would therefore fail validation.

Pomeranian evaluates runtime labels in source order. For consuming labels, [generated C++](../kir/switch_dispatch_cpp.go)
keeps comparisons next to the selected bodies so the checker can see when an
earlier match avoids a move. A native switch provides the break target.
A middle default connected by fallthrough uses indexed dispatch for the
remaining cases to avoid duplicating bodies. The [handwritten C++ comparisons](verification/switch-dispatch.md)
check evaluation order and destruction.

## Reinitialization

```ts
function result(): int64 {
  let counter = box(10)
  switch (boxRead(counter)) {
    case 10: {
      const previous = counter
      counter = box(boxRead(previous) + 32)
    }
    break
    default: { counter = box(42) }
    break
  }
  return boxRead(counter)
}
```

This [runnable example](../examples/switch-joins.kirsrc) returns 42. Case-local
owners are released automatically when their case scope ends. No manual move,
free, reference count or lifetime annotation is required.

## Availability at each exit

Every normal case exit and every explicit break contributes its owner state to
the switch continuation. This includes breaks nested in blocks or conditional
branches. If any reaching path consumed a binding without reinitializing it,
reading or consuming that binding after the switch is rejected. An owner moved
before the switch can become available when every reaching path initializes it.
Without a default, the no-match path retains the state after the last comparison.

A returning or throwing path does not reach the continuation. A continue targets
an enclosing loop, not the switch continuation. Nested switches collect their
own breaks; a loop's breaks belong to that loop. [Loop backedges](cpp-loop-joins.md) require restoration of every initially
available owner before another iteration. Consuming returns and breaks retain
their distinct exit states. Iteration-local owners may also be transferred.
Existing try/catch restrictions on exceptional outer-owner joins also remain.

Fallthrough enters a body from either direct dispatch or its predecessor.
Those two states join before validating the body. A possibly moved owner cannot
be read there until it has been reinitialized. The preceding case's local
owners and references have ended. A label sees the effects of the subject
and all earlier unsuccessful comparisons. Fallthrough skips label evaluation.
When multiple KIR values share a body, each possible match contributes to
the direct entry state.
See [condition and switch subject verification](verification/control-ownership.md).

The analysis checks all structural paths rather than assuming that a constant
condition makes an unsafe branch unreachable. It does not distinguish individual
payload values to prove a branch impossible.

## Safety and implementation

Caller consumption is still inferred across direct calls and forwarding helpers.
Readonly/mutable borrow checks, whole-record Ref freezing, constness and the ban
on partial field moves apply at every statement. References cannot be rebound or returned; case-local references cannot be
carried into another case. Borrowed parameters cannot be consumed.
[Hosted task handles](cpp-tasks.md#control-flow) share a future across case exits.
Strict freestanding restrictions remain in effect.

[Dispatch admission](../kir/borrow_switch.go) and
[ownership flow](../kir/switch_ownership_flow.go) are independent of source syntax
and identifier names. The join records only bindings visible outside the switch;
case-local bindings cannot escape. Availability is a compile-time property.
Existing braced C++ cases, native moves and RAII implement execution without
runtime join tables or new ownership bookkeeping. Bounded reassignment evaluates
the new allocation before releasing the old destination, so a full pool can
produce an ordinary absent result even when assignment subsequently frees a slot.

One valid alternative-consuming-return Box pattern currently trips a
[Koichiro false positive](verification/kenbi-switch-box-move.md). KIR accepts that
flow; native verification of that exact pattern is pending a checker correction.
The mandatory checker gate is retained.

The [verification report](verification/switch-joins.md) records independent Go
comparisons, negative validation, native/compiler memory checks and their limits.

[Shared/weak control values](cpp-shared-controls.md) use their own copyable
handle rules; this does not make generic/capability copy proofs less strict.

[Native C++ control values](cpp-native-controls.md) use the same owner flow
while retaining their trusted binding and nonthrowing class contracts.
