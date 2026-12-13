# Borrowed ownership in switch cases

Integer, string and boolean switches support scalar Box values, flat owning
records, bounded owners and immutable scalar Ref views. Cases may observe or
mutate an available outer owner and create their own owners and references.
Use explicit blocks for declarations inside source cases.

```ts
function result(): int64 {
  let counter = { value: box(40) }
  let observed = 0
  switch (boxRead(counter.value)) {
    case 40: {
      const view = boxRef(counter.value)
      observed = refRead(view).value
    }
    default: {
      counter.value = box(observed + 2)
    }
  }
  return boxRead(counter.value) // 42
}
```

The first case falls through. Its reference ends before the next case starts,
so the next case can replace the field. See the
[runnable example](../examples/borrow-switch.kirsrc).

## Ordered dispatch and body transfers

The subject may consume an owner once before dispatch. Each runtime label
may consume an available owner if evaluation reaches that comparison. Case bodies
may consume or return whole supported owners. [Switch joins](cpp-switch-joins.md)
check availability on every normal/break exit and fallthrough entry. A moved
owner must be reinitialized on every path that reaches a later use. A missing
default preserves the no-match state. Returning paths do not reach later uses.

Ordinary reads, readonly borrowing and mutable borrowing remain subject to
constness, initialization and alias rules. Outer references freeze all candidate
owners throughout their lexical lifetime. Case-local references end before the
next case starts. [Loop backedges](cpp-loop-joins.md) and try/catch retain their own transfer rules.

## Case scopes and evaluation

The subject evaluates once. Non-default labels evaluate left-to-right until
the first match, including labels physically after a default. The default runs
only when no label matches. Fallthrough executes the next body without
evaluating its labels again. String subjects retain their independent snapshot,
including embedded NUL bytes.

Each case owns its local scope. Local owners, views and aliases end before
fallthrough enters the next case, on switch break, on continue to an enclosing
loop, and on return. Checked bounded slots are released before the next case
or iteration allocates. Capacity exhaustion remains an ordinary absent result.
Case-local storage cannot be referenced from another case or outside the switch.

Nested switches, switches inside borrowed loops and loops inside cases compose.
An owner created before a nested switch is outer to that nested switch: it may
be borrowed there, then transferred after the nested switch ends. Callback-local
dispatch works without capturing outer owners or views. Private switches may
also be used behind value-only public C++ and scalar C ABI functions.

## Implementation and limits

[Switch dispatch](../kir/borrow_switch.go) checks the subject and each label
in evaluation order with the inferred ownership modes of the called functions. The
[shared control value walker](../kir/control_values.go) covers subjects, labels,
indices, statement types and nested bodies; generic type arguments still need
their independent copyability proof. The switch join analysis checks continuing transfers; existing ownership flow checks local moves,
references and mutable uses. Existing C++ dispatch emits braced native cases,
so RAII supplies cleanup without a new runtime mechanism.

No source grammar, KIR opcode, runtime borrow flag, reference count or manual
release is added. General availability-weakening loop fixpoints and exceptional ownership joins, escaped/rebound views,
and non-scalar/type switches remain
outside this expansion. Scalar-only generic/copyability helpers and strict
freestanding restrictions remain conservative. See
[borrowed loops](cpp-borrow-loops.md) and [verification](verification/borrow-switch.md).

[Shared/weak control values](cpp-shared-controls.md) use their own copyable
handle rules; this does not make generic/capability copy proofs less strict.

[Native C++ control values](cpp-native-controls.md) use the same owner flow
while retaining their trusted binding and nonthrowing class contracts.
