# Fixed-array inference for rest calls

A typed fixed array can provide the element type of a generic rest parameter.
The call packs independent owning values into the existing `Array<T>` storage:

```ts
function collect<T = string>(...values: Array<T>): Array<T> {
  return values
}

function result(): int64 {
  const fixed: int64[2] = [20, 22]
  const values = collect(...fixed) // Array<int64>, overriding the string default
  const empty: int64[0] = []
  const zero = collect(...empty)  // Array<int64>, with no elements
  return arrayRead(values, 0).value + arrayRead(values, 1).value + len(zero)
}
```

The [executable example](../examples/inferred-fixed-rest.kirsrc) additionally
checks that changing the returned pack preserves the original fixed array.

## Inference and selection

The first typed rest operand supplies exact element-type evidence. Fixed-array
variables, fixed-array-producing calls and typed zero-length arrays work
alongside dynamic arrays and ordinary values. All remaining operands must
satisfy that same element type. A default type argument is used only when no
argument supplies evidence. An untyped empty literal supplies no evidence:
`collect(...[])` uses the default, whereas an otherwise unconstrained generic
without a default requires explicit type arguments.

Non-generic rest overloads accept a fixed spread when its element type exactly
matches the candidate's rest element type. The fixed array's length, including
zero, does not change this rule. For example, an `int64[0]` distinguishes
`Array<int64>` from `Array<string>` rest overloads. Ordinary ambiguous calls
remain errors; this adds no numeric conversion, result-context ranking or
preference for fixed arity over rest. Generic overload groups remain unsupported.
The same selection path serves free, static and instance methods.

Private named functions, module arrows, local rest arrows, saved concrete
references and generic forwarding use the existing declaration checks. Source
reexports preserve the resolved declaration. Spreads still cannot supply fixed
parameter slots or omit a fixed head.

## Evaluation and ownership

Inference and overload selection retain a checked operand for ordinary packing.
Every producer is evaluated once, in source order, including a producer of a
zero-length array. There is no second invocation during lowering. Mixed fixed,
dynamic and ordinary values concatenate through existing checked operations.

Element copies retain the existing recursive copy proof for nested fixed
arrays, owning strings, records and typed callbacks. Symbolic element types
require that proof even when the fixed array has length zero. Modifying a
result or a retrieved owning value preserves the original. Private templates
and packs stay behind concrete exported wrappers rather than becoming part of
the public C++ or C ABI.

No new KIR opcode, runtime allocator, reference counter or manual release
operation is introduced. Packs remain hosted owning arrays with ordinary RAII
cleanup. Empty arrays do not make rest packing available in a strict bounded
or freestanding profile. See the [verification report](verification/fixed-rest.md)
for independent Go comparisons and compiler/runtime memory checks.
