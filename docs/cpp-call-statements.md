# Calls with discarded results

A supported call may be used as a statement when its return value is not
needed. The call and its arguments still execute; discarding a result does not
suppress bounds checks, traps or required cleanup.

```ts
function validatePacket(text: string): void {
  stringToBytes<8>(text); // Traps unless exactly eight bytes.
}
const consume = (value: int64): void => bitCast<uint64>(value);
function result(): int64 {
  parseInteger<int64>("2a", 16);
  (stringToBytes<3>("abc"));
  fromBytesLE<int64>(toBytesLE(42));
  consume(42);
  return 0;
}
```

This applies to named and computed calls, optional calls, integer conversions,
and supported generic builtins such as `parseInteger`, `stringToBytes`,
`bitCast`, `fromBytesLE/BE`, `sizeOf`, `alignOf` and `offsetOf`. The parser and
type checker share a call-kind classification rather than maintaining separate
lists for statement and arrow contexts. This does not add user-defined generics.

Calls are also accepted in existing comma-separated for initializers/updates,
if/switch action initializers, parenthesized call statements, and expression
bodies of local or top-level void arrows. Existing scoping and loop control
rules still apply. Each argument is evaluated once under the operation's normal
ordering rules. Temporaries use the normal generated C++ value lifetimes.

[Value-method calls](cpp-value-methods.md) can also discard their results.
`Map.set` and `Map.delete` require the updated map to be used. Assign it back
to the binding, for example `counts = counts.set("visits", 1)`, or return it.
Supported literal receivers include integers, booleans, byte strings and
nonempty fixed arrays; `[1, 2].total();` is a call statement when a matching
method exists. A bracketed destructuring assignment still requires `=` after
the binding pattern and remains distinct from an array-literal call.

The syntax does not permit arbitrary expression statements: bare literals,
arithmetic, comparisons and field reads remain rejected. For example,
`parseInteger<int64>("1").value;` is a field read, not a call statement. Use a
binding or a return when that value is needed. Invalid type arguments, argument
counts and operand types continue to fail during compilation even when the
result is discarded.

Ignoring the result of `parseInteger` does not assert that parsing succeeded;
inspect `ok` or use an explicit assertion for that purpose. A bad radix still
traps, independently of whether the result is consumed.

## Guarded calls

Statement-only conditional calls support ternary selection and boolean
short-circuit guards, including expression-bodied void arrows:

```ts
function notify(code: int64): void { formatInteger(code); }
function label(): string { return "ready"; }
function update(ready: boolean): void {
  ready ? notify(1) : label();
  ready && notify(2);
  ready || notify(3);
  ready ? (ready && notify(4)) : (ready ? label() : notify(5));
}
const action = (ready: boolean): void => ready ? notify(1) : label();
```

These forms lower to ordinary checked `if` statements and discarded calls.
Each condition executes once; only the reached calls execute. Conditions must
be boolean, with no JavaScript truthiness. Both branches are checked even if
one cannot execute. Each reached leaf must be a supported call; `ready && 1;`
and `ready ? notify(1) : 0;` are rejected. Nested guards and calls with different
discarded return types are allowed because no result value is joined.

The same forms work in for action lists and if/switch action initializers.
They retain normal automatic cleanup, owner-consume joins, borrow/capture
restrictions, error propagation and deferred calls. They do not extend `defer`
itself to accept a conditional action. Value-position ternaries and logical
expressions keep their existing type rules: `const x = ready ? notify(1) :
notify(2);` does not create a void value. Null-coalescing guarded statements and
general expression statements remain unsupported.

See [verification results](koichiro-compiler-verification.md) for differential,
negative and memory checks of these call contexts.
