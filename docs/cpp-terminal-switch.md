# Ownership transfers from returning switch cases

A non-fallthrough case may consume or return an existing scalar Box, flat owning
record or bounded owner when **every path through that case returns from the
function**:

```ts
function choose(first: Box<int64>, second: Box<int64>, useFirst: boolean): Box<int64> {
  switch (useFirst) {
    case true: return first
    default: return second
  }
}
```

Both parameters infer consuming ownership. Callers transfer them into `choose`
and cannot reuse the original bindings afterward. The selected owner becomes
the result; unselected owned parameters are released automatically when the
callee returns. No user move, free, reference count or lifetime annotation is
needed. See the [runnable example](../examples/terminal-switch.kirsrc).

## Return paths and continuing paths

The permission belongs to a complete case body, not to a known runtime subject.
Nested blocks, if/else returns and nested switches can establish that every
path returns. Bare returns from void functions work too. Recursive/forwarded
calls retain inferred consume modes. Metadata/value snapshots saved before a
call remain independent of the transferred owners.

A returning case never contributes a moved state to code after the switch:

```ts
function consumeOrRead(value: Box<int64>, key: int64): int64 {
  switch (key) {
    case 0: {
      const moved = value
      return boxRead(moved)
    }
    default: break
  }
  return boxRead(value)
}
```

Only the default path reaches the later read, so `value` is still available
there. A missing default similarly permits a no-match path. The function's
caller still transfers `value`, because some function paths consume it.

Subject and label transfers affect only paths on which they execute.
Continuing and fallthrough bodies use the more general
[switch join analysis](cpp-switch-joins.md). A case can consume on a returning
branch and preserve or reinitialize the owner on every continuing branch. Only
states reaching the continuation affect availability there. Throw paths retain
the existing exception policy and traps grant no safety exemption.

## Existing safety boundaries

Returning does not allow consumption of an explicitly borrowed parameter or an
owner observed by any live Ref. Aliases and selected views retain their ordinary
origin protection. Partial field moves remain forbidden; transfer a supported
whole owner or construct an independent value. A caller cannot reuse a consumed
argument, including one consumed through a forwarding helper.

[Loop joins](cpp-loop-joins.md) allow transfers from loop bodies, including
terminal cases, while requiring restoration on every continuing backedge.
Iteration-local owners may be returned too. Existing try/catch checks
still forbid consuming an outer owner across an exceptional join. References
cannot escape through the returned value or native/public ABI.

For bounded owners, the result retains the selected slot while unselected
parameters release their slots before the caller's next allocation in a later
statement. Absence
remains an ordinary checked result. The same rule applies when an absent owner
is selected; releasing an unselected present owner can make capacity available.

## Implementation and limits

[Case classification](../kir/borrow_switch.go) reuses the structured exit mask
for return-only cases. The [general join](../kir/switch_ownership_flow.go) records
normal/break states and combines fallthrough entries. Parameter consumption still
comes from ordinary call-graph inference. Existing C++ return/call emission moves
whole values and RAII releases the remaining owners.

No source grammar, KIR opcode or runtime ownership mechanism is added. General
availability-weakening loop fixpoints, exceptional consumption joins
and escaped/rebound references remain outside scope. Hosted-owner and
strict freestanding policies remain unchanged. See
[borrowed switches](cpp-borrow-switch.md) and [verification](verification/terminal-switch.md).

[Shared/weak control values](cpp-shared-controls.md) use their own copyable
handle rules; this does not make generic/capability copy proofs less strict.

[Native C++ control values](cpp-native-controls.md) use the same owner flow
while retaining their trusted binding and nonthrowing class contracts.
