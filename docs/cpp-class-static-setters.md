# Static setter properties

A source class can declare a static setter with one typed parameter:

```ts
class Counter {
  static set increment(value: Box<int64>) {
    boxWrite(value, boxRead(value) + 1);
  }
}

function result(): int64 {
  let value: Box<int64> = box(41);
  Counter.increment = value;
  return boxRead(value);
}
```

The [public CLI example](../examples/static-setters/main.kirsrc) returns `42`.
`Box` is automatically managed; the setter borrows its argument mutably, and
the caller retains the owner. The syntax also works with a transparent class
alias or a string-literal selector such as `Alias["increment"] = value`.

A static setter is a class-qualified private `void` function. It creates no
class instance, shared owner, reference count or backing static variable. The
body performs the requested operation; it may call existing source helpers or
reviewed C/C++ bindings. Mutable/runtime static fields are separate work.

## Signatures and ownership

The result annotation may be omitted or written `: void`. There must be exactly
one explicit concrete parameter. Destructured record parameters retain the
ordinary signature rules. Getter/setter pairs must agree on the property type.
A write-only setter is allowed; reading it does not return a setter function.
A getter-produced callback remains an ordinary callback when called.

Parameters use ordinary function argument inference and cleanup. Supported
scalars, strings, records, callbacks and managed owners retain their normal
contracts. An argument borrowed by the body stays with its caller; an argument
consumed by the body cannot be reused. Fresh owners and temporaries are cleaned
automatically. These are the existing KIR ownership rules, not an additional
static-property memory manager.

There is no `this` receiver. Setters cannot use generic, default or rest
parameters, return a value, collide with fields/methods, or be declared twice.
Class/alias qualifiers cannot silently reinterpret a local, parameter, captured
value or global constant with the same spelling as a type-only qualifier.

## Updates and ordering

Supported statement forms include:

- Direct `Class.property = value` and `Class["property"] = value` writes.
- Integer arithmetic, bitwise and shift compound updates; supported
  floating/complex arithmetic; owning string `+=`.
- Numeric prefix/postfix `++` and `--`, including for-loop update actions.
- Lazy `||=`, `&&=` and nullable-callable `??=` using existing boolean/callable
  rules.

An update requires a readable matching getter. Arithmetic updates evaluate the
getter once, then the right operand once, then call the setter once. Increment
uses the ordinary contextual numeric unit. Fixed-width wrapping and wide shift
counts keep their existing semantics. Logical updates evaluate the getter once;
the right operand and setter execute only when the condition requires a write.
A plain assignment does not evaluate the getter.

Compound updates and direct writes lower to ordinary checked calls and lexical
branches before KIR emission. Setter evaluation does not create runtime property
lookup, public C++ property syntax or a native property ABI. C++ comparisons use
explicit static-function calls with the same evaluation sequence.

The property itself cannot be called as its setter, used as an assignment
expression result, selected with a runtime key or mutated through a
getter-produced array/record snapshot. To modify a snapshot, first bind the
returned value and use its ordinary storage operations.

## Errors and module boundaries

Static setters retain the existing private-void source-error profile. A setter
with copied concrete integer/boolean parameters may propagate an error to a
surrounding `try`/`catch`. Other supported parameter types may handle errors
internally; they do not expand the existing escaping-error signature profile.
Native exception bridging and automatic side-effect rollback are not added.

Source class declarations still belong to the entry module. Setter bodies may
call imported helpers, including through scoped namespace aliases. Root public
scalar wrappers can cross ordinary C++ or selected C ABI boundaries without
publishing a native class/property ABI.

[Constructor initialization groups](cpp-constructor-static.md) accept static
writes alongside first field assignments, retaining their existing field,
control-flow and capture rules.

The existing **64 static declarations per class** budget counts methods,
getters, readonly constants and setters together. Existing input/type/class
budgets also apply. Invalid source rejects through diagnostics before native
execution; no resource-exhaustion or intentional crash test is required.

## Implementation

`classes.cpp` identifies declarations; `parser.cpp` retains writes as temporary
source statements and checks concrete signatures. `class_static_setters.cpp`
validates accessor pairs and lowers writes/updates to ordinary calls/branches.
`class_static_getters.cpp` shares the runtime-qualifier guard for reads/writes.
`check.cpp` invokes those helpers; KIR schemas and C++ emission remain unchanged.

See [executed verification](verification/class-static-setters.md).
