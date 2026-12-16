# Saturating integer arithmetic

`saturatingAdd(a, b)`, `saturatingSub(a, b)` and `saturatingMul(a, b)` compute an
integer result clamped to the operand type's representable range:

```ts
function result(): int64 {
  const upper = saturatingAdd(uint8(250), 10); // 255
  const lower = saturatingSub(uint8(3), 10);   // 0
  const signed = saturatingMul(int8(-100), 2); // -128
  return int64(upper) + int64(lower) + int64(signed);
}
```

Both operands must have the same signed/unsigned 8/16/32/64-bit type. The return
value has that type. When the exact mathematical result is representable, it is
returned unchanged; otherwise the nearest minimum or maximum is returned.
In particular, signed minimum multiplied by -1 saturates to signed maximum,
and unsigned subtraction below zero saturates to zero.

| Operation family | Out-of-range result |
| --- | --- |
| Ordinary `+`, `-`, `*` | Wraps to the existing fixed-width representation |
| `checkedAdd`, `checkedSub`, `checkedMul` | Wrapped value plus an overflow flag |
| `saturatingAdd`, `saturatingSub`, `saturatingMul` | Minimum or maximum scalar value |

Saturation does not report an overflow flag or trap. Use checked arithmetic when
exceeding a bound must be detected rather than silently clamped. Neither family
changes the behavior of ordinary operators.

Operands evaluate once, left to right. Right-hand integer literals are checked
against the left operand type. Explicitly typed operands are not implicitly
widened or converted between signed and unsigned types. The destination type
does not infer a narrower operand width: use `saturatingAdd(uint8(1), 2)` when
uint8 saturation is required. Ordinary functions and local callables shadow
these builtins by name.

The frontend and KIR validate operand/result types independently. C++ emission
uses Clang/GCC overflow intrinsics and selects bounds without first evaluating
undefined signed arithmetic. It introduces no allocation, exceptions or
arbitrary-precision runtime. Operand evaluation may still fail, and saturation
does not suppress such failures. Other compiler-family fallbacks and retained
Go output are not provided in this increment.

The [C++20 comparison](verification/scalar-overflow.md) covers signed and
unsigned saturation while a scalar allocation is live. The width tests
compare all six operations against wider arithmetic, including all pairs
of 8-bit operands. Larger integer widths use selected boundary values.
