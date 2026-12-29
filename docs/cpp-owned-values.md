# Automatically managed source owners

The hosted C++ source profile connects `Box<T>` to KIR's existing move-only
scalar owner. `T` is currently a concrete signed or unsigned 8/16/32/64-bit
integer, `boolean`, `float32`, `float64`, owning `string`, or a concrete scoped
native enum (`CppEnum`). Construction requires one value; an explicit `Box<T>`
context supplies the width for integer literals. Type aliases are transparent.
Ordinary scalar bindings remain ordinary values: this feature does not box
every integer or add heap allocation to existing scalar programs.

[Floating payloads](cpp-floating-owners.md) retain their width and stored IEEE
representation through observations, updates and ownership transfers.

```ts
type Counter = Box<int64>

function read(counter: Counter): int64 {
  return boxRead(counter)
}

function transfer(counter: Counter): Counter {
  return counter
}

function result(): int64 {
  const original: Counter = box(42)
  const before = read(original)
  const received = transfer(original)
  // Reading original here would be rejected: its ownership was transferred.
  return before + read(received)
}
```

`box(value)` constructs an owner; `boxRead(owner)` returns its scalar value.
`boxWrite(owner, value)` updates that payload and returns `void`.
There is no source `free`, `delete` or required move annotation. A declaration
or assignment from another owner transfers ownership instead of copying the
allocation. `const` prevents rebinding and mutation through that binding but
does not prevent ownership transfer into a new binding or consuming function.
A mutable binding can be reinitialized with a new owner after transfer.

## Inferred calls and cleanup

KIR infers a read-only borrow for a direct function parameter that only reads
its owner. Repeated read-only borrows of the same owner are allowed. A function
that transfers, returns or rebinds that parameter consumes it; this inference
propagates through direct calls. Generated C++ uses a const reference for the
borrow and a move-only value for consumption. A scalar-owner parameter that
updates its payload becomes a mutable reference instead. These effects reach
a fixed point through recursive call graphs; consumption takes precedence
when a function both updates and transfers the same parameter.

## Call-scoped mutable borrowing

```ts
function add(counter: Box<int64>, amount: int64): void {
  boxWrite(counter, boxRead(counter) + amount)
}

function result(): int64 {
  let counter: Box<int64> = box(40)
  add(counter, 2)
  return boxRead(counter) // 42: the caller's original storage was updated
}
```

No borrow/move annotation is required. The generated C++ parameter is `T&`;
the write replaces only the scalar payload, without allocating another Box
or adding reference counting. A call-scoped mutable borrow ends when the call
returns. It neither consumes its owner nor creates a source-visible reference
that could escape. Calls returning an owner transfer it instead of returning
a reference; an explicitly borrowed KIR parameter cannot be returned or stored
as an owner.

The mutable receiver must be an existing variable or a
[direct Box field of a mutable owning record](cpp-mutable-owner-fields.md),
not a temporary or selected record base. A `const` Box cannot be updated directly or passed through a chain of
mutable-borrowing calls. Read-only local metadata survives KIR serialization;
the driver checks it before producing C++. Moving a const binding into a new
`let` owner remains valid: this is binding mutability, not immutable storage.

The [lazy value operators](cpp-lazy-owners.md) `?:`, `&&` and `||` finish their
guard before the selected value path, with branch-aware moved-state joins and
call-scoped borrowing on existing Box variables.

The `boxWrite` builtin evaluates its scalar RHS completely before replacement,
so the read-modify-write example above is valid. A nested RHS call may read the
same owner but cannot mutate or consume it. Other call arguments and sibling
operands retain conservative whole-expression exclusivity: `add(p, boxRead(p))`
and `update(p) + read(p)` are rejected. Evaluate the read into a scalar local
first. Repeated read-only borrows such as `sum(p, p)` are valid; overlapping
mutable/read or mutable/mutable borrows are not. Independent owners may be
borrowed together.

## Optional read-only scalar references

`Ref<T>` observes an existing scalar Box without owning or copying its
allocation. Its payload types are the same nine concrete types supported by
Box. Reference locals must be initialized `const` bindings; aliases are
transparent. These references currently belong to the hosted source profile.

```ts
function read(view: Ref<int64>): int64 {
  const found = refRead(view)
  if (!found.ok) { return -1 }
  return found.value
}

function result(): int64 {
  let counter: Box<int64> = box(40)
  let before: int64 = 0
  {
    const view = boxRef(counter)
    const alias = view
    const empty: Ref<int64> = null
    before = read(view)
    // refEqual(view, alias) is true; empty == null is true.
    // boxWrite(counter, 41) or transferring counter here is rejected.
  }
  boxWrite(counter, 42) // The observations ended with their lexical scope.
  return before + boxRead(counter) // 82
}
```

`boxRef(owner)` requires an existing Box variable or a
[direct Box field of a stable whole-record variable](cpp-record-field-references.md),
including read-borrowed parameters and const owners. Temporary and selected
record bases remain rejected. Stored field references freeze their whole
containing record until the reference scope ends.
`refHas(view)` and comparisons with contextual `null` test presence.
`refRead(view)` returns an owning value record `{ ok: boolean, value: T }`:
absence produces `ok: false` and zero/false, not a process fault or an unchecked
dereference. A presence check is optional; reading a null reference is defined.
The result record contains a scalar snapshot, not a reference into the Box.
`refEqual(left, right)` requires matching payload types and compares storage
identity, not payload equality. Two live Boxes with equal values remain
distinct; two null references compare equal.

Copies of a reference keep the same lexical origin. While any stored
observation lives, its owner's payload cannot be mutated, its allocation
replaced, or its ownership transferred. This applies through forwarded calls,
copies, nested blocks and branches. A reference's last syntactic use does not
shorten its lifetime: it ends at the enclosing block's exit. A call/expression
can also use `read(boxRef(owner))` without storing a reference; that temporary
observation ends with the expression. A null reference freezes no owner.

Direct and imported functions can receive Ref descriptors and return scalar
snapshots. A call cannot combine an observation of an owner with an exclusive
use of that same owner, even if the observation is temporary. Independent
owners can be borrowed together. Ref descriptors are immutable values with a
private `const T*` representation in generated C++; constructing/copying one
adds neither a heap allocation nor a reference count. The language does not
expose that pointer or require user release/lifetime annotations.

References cannot be returned, rebound, captured in callable environments,
stored in records/arrays/containers, used as generic arguments or transported
through public/native APIs. Mutable references, conditional reference values,
loop/switch reference joins, stack/native-address references and general
projected lifetimes remain pending. These restrictions are enforced in KIR,
not just in the parser. The retained Go emitter explicitly rejects Ref KIR.

## Owning structural records

Records can store direct Box fields alongside ordinary copyable data:

```ts
type Resource = { payload: Box<int64>, tag: int64 }

function make(payload: Box<int64>): Resource {
  return { payload: payload, tag: 7 }
}

function read(resource: Resource): int64 {
  return boxRead(resource.payload) + resource.tag
}

function transfer(resource: Resource): Resource {
  return resource
}
```

Constructing this record consumes its field owners. Moving, returning or
reassigning the whole record transfers ownership of every field. A read-only
function borrows the record; its Box fields can be passed to a read-borrowing
Box parameter or read with `boxRead`. Borrowing a field of a returned temporary
is valid for that immediate read. The record cannot be implicitly copied.
Copyable fields may themselves contain ordinary records/arrays/strings.
[Read-only owner projections](cpp-owner-projections.md) also compose with lazy
value expressions and direct borrowing calls, including selected/temporary
record bases and independent metadata snapshots.

The generated builder evaluates field expressions once in source order, then
initializes every field directly in canonical layout order. No default or
partially initialized Box is introduced. Scope exit and early return destroy
all remaining field owners. Whole-value reinitialization destroys the old
record's resources through ordinary C++ move assignment.

Field extraction into a new owner, nested owning records and owner arrays are
rejected. [Direct scalar Box field replacement](cpp-owner-field-replacement.md)
installs a whole incoming Box and releases the old field automatically.
[Copyable metadata fields](cpp-owned-record-metadata.md) can be assigned or
updated through a stable mutable root without transferring the record.
[Box payload updates](cpp-mutable-owner-fields.md) support direct writes and
call-scoped mutable field borrowing on an existing mutable record.
[Whole-record spread](cpp-record-spread.md#whole-owning-record-operands)
consumes its source and automatically releases overwritten field owners.
Use whole-record transfers or direct Box field replacement for owners; partial
moves and escaping mutable references require a later lifetime model. These restrictions also apply to raw KIR, not
only frontend syntax.

Discarding a fresh constructor/call result destroys that temporary normally.
Raw KIR may also discard a fresh `record-merge` result; its snapshots and result
are materialized and destroyed.
Raw KIR cannot discard an existing owning record or a bare move expression:
a C++ cast to `void` would not materialize and destroy a new owner, so treating
it as a transfer would give an incorrect lifetime model. This is not a manual
release API.

The existing runtime uses `std::unique_ptr<T>` and scope-based destruction.
Reassignment releases the previous allocation. Leaving a lexical scope or
returning early destroys its remaining owners. This is automatic ownership,
not GC, reference counting or user-managed allocation. Each box currently
allocates one scalar on the hosted heap; no allocation-free or performance
equivalence claim is made. Allocation failure follows the existing KIR
fail-stop policy; a recoverable allocation result is not available yet.
The Box storage policy applies only when a program chooses this API.
Custom allocators and arbitrary native resource owners remain separate work.

### Choosing the release point

A function can consume a Box and release it when the call returns. A read
or update through a nonconsuming parameter borrows the same storage. The
backend emits Koichiro `@borrows` contracts for those parameters and keeps
the distinction between const and mutable references in C++. A consuming
parameter must never receive this inferred annotation.

```ts
// @frees(owner)
function release(owner: Box<int64_t>): void {}

function result(): int64_t {
  // @allocator
  const owner = box(42);
  const value = boxRead(owner);
  release(owner);
  return value;
}
```

Here `release` is a user-defined function. The generated guard releases the
payload on exit. The Box no longer holds that payload, so its destructor
will not release it again. Reading or releasing the consumed binding again
is a KIR error. The [complete example](../examples/memory-policy/main.pome)
also wraps allocation, mutation, observation and release in `sumPair`.
See the [verification record](verification/memory-policy.md).

Source-module functions can accept and return boxes and owning records,
including through renamed imports. Owners may also remain private inside
libraries whose exported C++ or C APIs use supported scalar signatures. Neither
a Box nor its owning record is a public ABI type. Owning-record KIR currently
requires C++ output; the retained Go emitter rejects it explicitly.

## Rejected operations and boundaries

The normal source compiler driver validates KIR before emitting either KIR or
C++. It rejects reads after consumption, conflicting borrow/consume uses in
one expression, duplicate exclusive arguments and self-dependent replacement.
If/else joins track transfers on paths that reach the join; a returning branch
does not invalidate an owner on the other path. Separate statements can be
used to sequence a read before a later transfer.

Owner payloads are not yet floating-point, string, aggregate, nested-box or
generic types. Nested owning records, owner arrays, first-class owner function
signatures, generic specialization with owners, general native-owner conditional
contracts, partial field moves, ownership effects in
loops/switches, mutable aggregate borrows, escaping references and public owner
transport remain unsupported.
These cases are rejected rather than lowered to copies or unchecked pointers.
Freestanding output continues to reject hosted allocation.

[Owner-valued conditionals](cpp-owner-selection.md) support whole Box/BoundedBox
and owning-record alternatives, selected constructors and direct factories.
They use the same move/borrow restrictions and automatic cleanup described here.

An additional, separate native-object path uses
`CppObject<"header.hpp", "namespace::Class">` and catalog-described constructor
and const/mutable method operations. It stores a nonthrowing move-only class
inline with automatic destruction rather than allocating a Box wrapper.
Private helper calls, transfers, replacement and const-owner mutation checks
reuse this ownership model. General external resource/deleter protocols, owner
fields and public native owner signatures are not enabled; see
`docs/cpp-binding-catalog.md` for the exact contracts and restrictions.

The standalone `kir-source` executable emits frontend KIR; the driver performs
the subsequent KIR ownership validation. Consumers invoking `kir-source`
directly must validate that IR rather than treating it as executable output.

## Coverage accounting

The 48-goal source plan's automatic-ownership first-use gate requires actual
resources with automatic release through calls, returns and aggregate storage.
The tested Box/flat-record scope meets this gate and earns partial coverage,
not completion of general ownership. Call-scoped scalar read/mutable borrows,
alias/escape rejection and automatic cleanup also meet the separate borrowing
goal's first-use gate; that goal remains partial, not general lifetime support.

Tests are in `internal/cppfrontendtest/owned_values*_test.go` and
`internal/cppfrontendtest/owned_records*_test.go` and
`internal/cppfrontendtest/owned_borrows*_test.go`: independent
handwritten Go oracle, all supported integer widths and booleans, inferred
borrowing/consumption, transfer chains, reinitialization, scoped/early-return
cleanup, source imports, private library owners, unsupported cases and compiler
memory checks. Owner-record checks additionally cover aggregate storage,
source-order construction, whole-value moves and all nine payload types.
KIR validation tests include `kir/owned_records_test.go` and
`kir/owned_borrows_test.go`. Optional references additionally use
`internal/cppfrontendtest/scalar_references*_test.go` and
`kir/scalar_reference_test.go`. Results are recorded in
`docs/koichiro-compiler-verification.md`.

## Build-sized optional boxes

`BoundedBox<T>` is a separate automatic owner for fixed-width integers,
booleans and binary32/binary64 floats. `tryBox(value)` attempts to acquire a slot in the generated artifact's
fixed scalar pool; exhaustion produces an absent owner without throwing,
terminating the process or allocating from the heap. Allocation failure is part
of this API's ordinary result, not an exceptional test path.

```ts
type Counter = BoundedBox<int64>;

function update(counter: Counter, value: int64): boolean {
  return boxWriteChecked(counter, value);
}

function result(): int64 {
  let counter = tryBox(40);
  if (!boxHas(counter)) { return -1; }
  update(counter, 42);
  const found = boxReadChecked(counter);
  return found.value; // 42; the owner releases its slot automatically.
}
```

Select the pool capacity at build/generation time:

```sh
pomeranian -frontend <checked-frontend> -box-slots 4 input.kirsrc
```

`kir-source` accepts the same option. The permitted range is 0..4096; zero is an
explicit empty pool and missing capacity is an error when bounded owners are
used. The source driver records the choice as `boxSlots` in KIR and rejects a
frontend-supplied capacity that disagrees with the requested build. There is no
default hidden pool or source-level setting that overrides the build limit.

All nine payload types share that one pool, rather than receiving independent
per-type quotas. `boxHas(owner)` returns presence. `boxReadChecked(owner)` returns
`{ok, value}`, with a zero/false payload when absent. `boxWriteChecked(owner,
value)` returns false for an absent owner and otherwise updates existing bytes;
it does not allocate. Observations and updates require a variable receiver.
The checked read returns a scalar snapshot, not a reference into the pool.

Whole-owner moves and consumed results transfer the slot; they do not allocate
or release it prematurely. Scope exit, early return, overwritten owners and
discarded fresh factory results release automatically. There is no user release
API. Read-only/mutable helper borrowing and const-owner checks follow the Box
rules. A builtin update finishes its RHS read borrows before writing, so
`boxWriteChecked(p, boxReadChecked(p).value + 1)` is valid. More general
conflicting call operands still require separate statements.

Replacement evaluates its RHS before destroying the target. At a full capacity,
`p = tryBox(next)` can therefore replace `p` with an absent owner and then free
the old slot. Use `boxWriteChecked` for in-place updates, or construct a separate
candidate and check its presence before transferring it. Function-local owners
returned to a caller keep their slot until the receiving owner ends.

The implementation stores a fixed array of slot flags and eight-byte payload
buffers, plus a slot index in each owner. Exact object/padding sizes depend on
the target ABI. Payloads are copied as bytes between validated scalar values;
the API exposes neither raw pointers nor user-managed storage. Claim/release
uses lock-free atomic booleans, with a target compile-time assertion. Allocation
tries at most the configured number of slots; a failed claim does not wait for
another owner to release. This is not a wait-free or worst-case execution-time
proof, nor a supported source-level concurrency feature.

This first pool is private to one generated translation unit. Different compiled
artifacts have independent pools. Its quota does **not** bound regular Box,
strings, arrays, maps, external native classes, stack use or total process memory.
It does not turn a hosted module into a freestanding module; `-freestanding`
currently rejects this option. General resource/byte budgets, target memory-map
placement, aggregate storage, callbacks, escaping observations and public owner
ABI remain separate work. The pool itself requires no allocator or reference
counter, but other code in the same program can still allocate.

`internal/cppfrontendtest/bounded_boxes*_test.go` covers independent handwritten
Go comparisons, zero/full capacities, all payload widths sharing a quota,
transfers/replacement/early returns, source modules, private library use,
unsupported cases, compiler memory checks and an object-symbol check for heap
or atomic lock-fallback dependencies. KIR and build-option checks are in
`kir/bounded_boxes_test.go`, `internal/sourcecompiler/bounded_boxes_test.go` and
`internal/sourcecli/bounded_boxes_test.go`. Executed outcomes are recorded in
`docs/koichiro-compiler-verification.md`.
