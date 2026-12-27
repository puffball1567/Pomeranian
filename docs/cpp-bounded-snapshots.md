# Checked bounded snapshots in owner calls

Direct calls, including [closed generic instantiations](cpp-generic-owners.md),
can combine stable owner arguments with independent
checked observations of temporary bounded owners:

```ts
function add(counter: Box<int64>, amount: int64): int64 {
  boxWrite(counter, boxRead(counter) + amount)
  return boxRead(counter)
}

function result(): int64 {
  let counter: Box<int64> = box(40)
  return add(counter, boxReadChecked(tryBox(2)).value)
}
```

The [complete example](../examples/bounded-snapshots.kirsrc) returns 42 with
`-box-slots 1`. Capacity zero is supported too: the checked read is absent with
a zero value, so the same source returns 40. Exhaustion remains an ordinary
checked result and does not terminate the process.

## Snapshot and lifetime rules

`boxHas` copies a boolean; `boxReadChecked` copies `{ok, value}`. Neither result
contains an owner token or reference. Eligible temporary receivers are bounded
constructors, factories accepting independent copy values or stable eligible
resources (including closed generic instantiations), and
conditional selections of eligible bounded owners. Payload families are boolean
and signed/unsigned 8/16/32/64-bit integers, plus `float32`, `float64` and
[concrete scoped native enums](cpp-native-enums.md#shared-and-bounded-enum-storage).

The existing operand staging evaluates each checked snapshot into its own value
local. A temporary receiver is destroyed at that staged full-expression boundary,
releasing its slot before the next argument and before the callee. Thus two
successive temporary snapshots can both succeed with a one-slot pool. A callee
can also allocate that slot after receiving the copied result. This extends the
existing scalar-only observation convention to mixed calls.

Observing an existing bounded variable retains its borrowed owner and occupied
slot. Selecting an existing owner retains the ordinary conditional transfer
rules: the selected token is moved and destroyed after observation, while
unselected tokens keep their runtime lifetimes. Static joins still reject later
uses of any possibly transferred binding. Same-owner alias conflicts, constness,
live-reference exclusions and caller moved-state checks remain enforced.

Stable Box variables, supported flat owning records, native owners, bounded
variables and readonly/mutable Box field borrows can receive these independent
value operands. Borrowed fields remain anchored in their whole record. A
mutable/consuming owner cannot coexist with a conflicting snapshot payload read
of that same root. Callbacks may use local owners; outer-owner captures keep
their separate restrictions. Lazy conditional/logical operands evaluate only
their selected snapshots.

## Scope and cost

This adds an eligibility proof, not a new allocator, reference count or lifetime
wrapper. Snapshot copies are fixed scalar/record values and add no owner heap
allocation. Explicit factories and ordinary copied values retain their own
costs. The pool scan and atomic slot operations keep the existing bounded-box
implementation; this is not a throughput or WCET guarantee.

[Independent temporary owners](cpp-owner-temporaries.md) may be passed as
mixed-call owner arguments. Factory resource arguments may be whole supported
owners or [supported borrowed Box fields](cpp-temporary-fields.md).
Closed copyable generic arguments are allowed; symbolic/resource type arguments,
reference/channel factory parameters and shared/task input lifetimes retain
separate restrictions. See
[owner-taking factories](cpp-owner-factories.md) for the expanded rules. An independent factory may receive ordinary scalar/collection values,
but this extension does not verify arbitrary foreign contracts. Native bindings
retain their explicit trust boundary.

Ordinary hosted Box/record/native owners stay hosted. Combining their calls with
checked pool observations does not bound the total heap or establish a
freestanding allocation profile. Public C++/C ABI wrappers keep ownership
representations private.

[Snapshot eligibility](../kir/stable_bounded_snapshots.go) reuses the existing
[bounded observation proof](../kir/bounded_boxes.go) and
[owner-selection rules](../kir/owner_selection.go).
[Operand staging](../kir/call_arguments_cpp.go) and ordinary ownership flow
supply execution and alias enforcement without a new runtime path. See the
[verification report](verification/bounded-snapshots.md) for finite Go models,
slot/resource observations, allocation counters and memory-tool evidence.
