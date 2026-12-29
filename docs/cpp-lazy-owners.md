# Conditional values with automatic owners

Value conditionals (`?:`) and boolean short circuit (`&&`, `||`) compose with
observations and checked calls on existing `Box<T>` and `BoundedBox<T>` variables.
The condition runs once, before the selected path. Unselected branches do not run.
Copyable results retain their ordinary value semantics.
[Owner-valued conditionals](cpp-owner-selection.md) additionally transfer whole
owners or construct the selected result.

```ts
function bump(counter: Box<int64>): int64 {
  boxWrite(counter, boxRead(counter) + 1)
  return boxRead(counter)
}

function result(): int64 {
  let counter: Box<int64> = box(40)
  const enabled = boxRead(counter) > 0 && bump(counter) == 41
  return enabled ? bump(counter) : boxRead(counter)
}
```

The example returns 42. The final expression evaluates one branch, and the
call-scoped borrow used by the condition has ended before that branch begins.
No borrow annotation or release call is required. The
[runnable example](../examples/lazy-owners.kirsrc) also exercises ownership transfer.

## Transfers and joins

```ts
function take(owner: Box<int64>): int64 {
  const received = owner
  return boxRead(received)
}

function choose(flag: boolean): int64 {
  let owner: Box<int64> = box(7)
  const value = flag ? take(owner) : take(owner)
  owner = box(42)
  return boxRead(owner) + value
}
```

Each alternative may consume the same owner because only one alternative runs.
The consuming callee owns the moved allocation and releases it automatically.
Reinitializing the caller's binding restores its usability.

The compiler validates the guard, forks its post-guard ownership state for the
alternatives, then joins possible moved states. If **either** reaching path may
consume an owner, a subsequent read of that owner is rejected until reinitialization.
This also applies to a consuming RHS of `&&` or `||`, even when the RHS might
be skipped. A consuming condition cannot be followed by a branch that reads
the consumed owner. Static validation checks every branch, including branches
whose guards happen to be constant.

## Borrowing and value composition

Alternative mutable borrows are allowed. Guard observations/mutations finish
before the selected value path. Nested lazy expressions preserve that sequencing.
The strongest ownership effect remains visible to enclosing expressions: an
unordered sibling that aliases a mutable or consuming use is still rejected.
Overlapping aliases within a single call also remain rejected.

Const owner mutation, double consumption within one path, reads after a possible
move, and mutation/transfer while a lexical `Ref<T>` observation lives remain
errors. References retain their lexical lifetime; this extension does not infer
shorter reference lifetimes or allow conditional references to escape.

Supported copyable results include the existing scalar, string, fixed/dynamic-array
and record value families. Calls with comparable generic values and explicit
concrete Box parameters compose, as do callbacks that create/use their own local
owners. This does not enable capturing an outer owner in a callback. Private
owner effects can be used inside separately compiled public C++ and scalar C ABI
wrappers without exposing owners in the public signature.

## Checked bounded storage

`BoundedBox` observations and updates use the same branch analysis. Checked
record results remain values; an empty pool produces ordinary failure/zero
results. A consuming call releases its slot before a following statement can
reuse it. Build-time capacity and normal expression/assignment ordering retain
their existing contracts. Reinitialization does not promise that an initializer
can reuse storage still occupied by the old value.

## Scope and cost

The observation/call path admits direct Box variables. The owner-valued path
also admits the whole-variable, constructor, literal and factory branches
documented separately. [Temporary owner arguments](cpp-lazy-owner-temporaries.md)
add constructors/factories/whole selections to checked calls and Box reads.
Partial field moves, native C++ owner conditional contracts, conditional
Ref creation, generic owner specialization and general owner loop backedges
remain unsupported. Existing checked operations and generic copyability constraints
are retained. The strict nonallocating source profile still rejects Box storage;
configuring a bounded pool is not a blanket freestanding acceptance guarantee.

Generated C++ uses immediately invoked `if/else` value-selection lambdas for
Box operand trees, native boolean lazy operators, and inferred borrow/move calls. Branch joins are compiler analysis; no runtime join flags, reference-count
operation or separate guard allocation is introduced. Called functions and
selected containers retain their normal storage/copy costs. Source code does
not acquire manual memory-management obligations.

## Verification

The frontend's existing [typed checking](../frontend/cpp/check.cpp) and
[KIR lowering](../frontend/cpp/lower.cpp) already represent these source expressions.
The new [lazy ownership analysis](../kir/lazy_ownership.go) checks admissible
Box operands and joins alternative states. The
[ownership effects walk](../kir/ownership_effects.go) retains enclosing aliases,
and the [moved-state walk](../kir/ownership_validate.go) validates each runtime path.
[Value selection emission](../kir/conditional_expression.go) exposes mutually
exclusive Box paths through structured `if/else` statements. Boolean short circuit
and conditionals without Box operands retain their native operator representation.
The [Koichiro reproducer](verification/kenbi-lazy-owner-expression.md) records the
wrapped-owner conditional-expression false positive and the checked structured form.

Tests compare complete values and mutation traces with handwritten Go, including
both boolean outcomes, nested lazy branches, conditional consumption, reinitialization,
callback-local cleanup, generic imports, container results and floating neighbors.
Zero/one-slot pools and separately compiled C++/C ABI clients have independent
references. Static KIR tests cover moved-state joins, alias/reference/const
rejections, metadata/type boundaries and canonical transport. Compiler fixtures
distinguish frontend rejection from rejection during checked KIR validation.
Executed modes and exclusions are recorded in
[the verification report](verification/lazy-owners.md).
