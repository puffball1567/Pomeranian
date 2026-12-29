# Optional calls to known functions

An optional call remains a void operation: it invokes a non-null callee and
discards the result. For statically known non-generic source functions with
fixed parameter lists, the frontend now selects exact overloads from supplied
argument types and applies trailing defaults.

```ts
function visit(value: int64, copy: int64 = value): void {}
function visit(value: boolean): void {}

class Events {
  static visit(value: int64 = 42): void {}
  static visit(value: boolean): void {}
}

function result(): int64 {
  type Local = Events
  visit?.(int64(7))
  visit?.(true)
  Local["visit"]?.()
  const saved: (value: int64) => void = Local.visit
  saved?.()
  const arrow = (value: int64 = 42): void => {}
  arrow?.()
  return 42
}
```

The [runnable example](../examples/optional-known-calls.kirsrc) returns `42`.

## Selection and evaluation

Selection shares the ordinary exact-type/arity overload resolver. There is no
C++ implicit conversion ranking or result-type guessing. An untyped integer
literal uses the same context/inference rules as an ordinary call. Ambiguous
overloads or incompatible arguments reject even though the syntax is optional.

A known immutable function reference retains its selected declaration and
default provenance. Copying that `const` alias preserves it. Noncapturing
local arrows use the same mechanism. Creating an alias evaluates no defaults.
Supplied arguments are evaluated once, in order; missing values then initialize
left to right inside the existing checked default adapter. A default may use
an earlier argument. Supplying a value bypasses that default.

Class qualifiers retain their lexical alias and runtime-binding checks.
Getter-produced function values evaluate the getter before arguments; a null
result skips all arguments. They are not mistaken for static method identities.

## Runtime values and limits

Mutable bindings, callback parameters and selected/returned/getter-produced
pointers retain their ordinary full-signature optional-call rules. Their null tests and lazy argument
evaluation remain unchanged. In particular, an arbitrary pointer does not
acquire defaults from a declaration with the same name.

[Saved captured callables](cpp-captured-optional-defaults.md) also retain
defaults when their immutable target and environment are proved. This includes
scope-bound aliases, immediate arrows and saved value-method receivers.

[Generic optional calls](cpp-generic-optional-calls.md) also reuse ordinary-call
inference, explicit type arguments, type defaults and trailing value defaults
for known fixed-arity generics. [Direct optional source and rest calls](cpp-optional-source-calls.md)
also support named/static rest groups and direct instance/extension methods.
Explicit type arguments do not bypass ordinary generic/local-value validation.

The selected callable must have a representable function-value signature.
Explicit owner/reference parameters or results keep their existing restrictions.
An omitted owning default may stay inside a zero-argument adapter whose public
callable signature is representable; ownership and automatic cleanup are still
checked inside that adapter. Discarded owning results use ordinary destruction.

Resolution creates an ordinary function reference and optional call in KIR.
No runtime default dictionary, new memory-management operation or KIR opcode is
added. This is a usable extension of existing partial function/method goals,
not complete C++ overload or callback compatibility.
