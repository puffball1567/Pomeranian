# Anonymous functions in generic declarations

Anonymous functions inside a named generic declaration can use its type
parameters in their signatures, bodies, captures and default arguments.
They retain the enclosing constraints rather than becoming untyped helpers.

```ts
function retain<T extends comparable>(values: [4]T, needle: T): Array<T> {
  const expected = needle
  return filter(values, (value: T) => value == expected)
}

function result(): int64 {
  const values = retain<int64>([21, 0, 21, 0], 21)
  return reduce(values, (sum: int64, value: int64): int64 => sum + value, 0)
}
```

The [executable example](../examples/generic-arrows.kirsrc) returns 42. Fixed
and owning array callbacks, synchronous nested callbacks, immediate invocation,
local capture-free function values and supported scope-bound captured-callable
aliases use the same lexical type forwarding.
Checked [default-bearing const aliases](cpp-default-aliases.md) also retain
their adapters through parentheses, module references and nested saved calls.
Local arrows with expressions, blocks or destructured parameters can infer
their return type under the same enclosing constraints and capture rules.
Every value-returning branch must infer the same type.

## Lexical type arguments

Private lifted functions carry all enclosing type parameters in declaration
order, including parameters used only in a body, capture or omitted default.
Every reference forwards the matching lexical type arguments explicitly;
inference from the callable's visible parameter list is not enough.

```ts
function bodyOnly<Z extends integer, A extends comparable = string>(value: A): A {
  const saved = value
  return ((ignored: int64 = 0): A => {
    const width = sizeOf<Z>()
    return saved
  })()
}
```

The private helper still needs `Z` although it has no `Z` value argument.
An omitted default is evaluated only on the call that omits it; supplying a
value skips that default. Bound aliases and nested saved callables retain both
their immutable value environment and their lexical type arguments. The
compiler does not copy outer type defaults into a new inference context or
reorder parameters alphabetically.

[Optional calls](cpp-generic-optional-calls.md) also retain these lexical
arguments and trailing defaults through immediate arrows, scope-bound aliases
and nested saved callables. Their result is discarded with ordinary automatic
cleanup; no optional-parameter function-pointer type is introduced.

[Module-level generic arrows](cpp-module-arrows.md) may declare new type
parameters. Local anonymous functions inherit their enclosing parameters and
cannot declare a new generic list. All forwarded arguments still need the
existing callable-value copy proof: numeric, integer, floating, ordered or
comparable bounds provide it; an unproved `any` argument does not, including
parameters absent from a callable's visible signature. Generic operations
continue to require their own appropriate constraints.

## Capture and storage rules

Captured values must be initialized immutable bindings under the existing
scope-bound rules. Function parameters that need to be captured can first be
saved in a `const` binding. Environments remain synchronous and nonescaping;
mutable/shared captures, writes through captures, owner/reference captures and
returning a captured environment remain unsupported. Generic type forwarding
does not relax these lifetime or capability checks.

Fixed/dynamic array algorithms snapshot input and captures before iteration.
Callback arguments and results retain ordinary independent value ownership,
including strings and nested owning storage. Capture-free function values use
the existing value-ABI adapter; private generic borrows refer only to that
invocation's snapshots. There is no new KIR opcode, runtime closure object,
garbage collector, user lifetime syntax or manual release operation. Required
value copies may still allocate; this feature makes no speedup claim.

Nullable collection predicates still need structural non-null evidence or an
explicit fallback. Empty inputs retain ordinary argument evaluation and do not
weaken the callback or copy proof. General escaping closure lifetime, mutable
environments and public native generic callback ABI remain separate work.

## Verification

`TestCPPFrontendGenericArrows` compares 512 pairs across twelve integer,
boolean, floating and string families with handwritten Go. Each case compares
ten complete owning arrays, one complete fixed array and five scalar
observations. It covers `filter`, `map`, fixed/owning `flatMap`, captures,
aliases, nested immediate calls, callback fallbacks/conditionals and dependent
defaults. Exact NaN payload/sign, signed-zero bits and all string bytes are
preserved in copy observations. Declaration-order/body-only type parameters
and defaulted outer type arguments are exercised separately from inference.

Independent effect cases compare three complete values and traces for supplied
and omitted defaults, empty/nonempty input and nested bound aliases. Accepted
and normally rejected compiler inputs cover recursive owning record signatures,
numeric constraints, unproved types, mutation, escapes and invalid callbacks.
Actual native modes and memory results are recorded in
[compiler verification](koichiro-compiler-verification.md).
