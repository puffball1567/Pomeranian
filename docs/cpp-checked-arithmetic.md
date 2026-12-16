# Checked integer arithmetic

`checkedAdd(a, b)`, `checkedSub(a, b)` and `checkedMul(a, b)` accept two integers
of the same fixed-width type and return a structural value record:

```ts
function result(): int64 {
  const sum = checkedAdd(uint8(250), uint8(10));
  assert(sum.overflow);
  assert(sum.value == uint8(4));

  const { value, overflow } = checkedMul(int64(1024), int64(4096));
  if (overflow) { trap(); }
  return value;
}
```

The result is `{ overflow: boolean, value: T }`, where T is the operand type.
Signed and unsigned 8/16/32/64-bit integers are supported. Overflow is true when
the exact mathematical result is outside T's representable range. In either
case, value contains the result truncated to that width, interpreted with the
existing signed two's-complement semantics. Unsigned subtraction below zero
also reports overflow. No exception or trap is introduced by the arithmetic
itself; evaluation of either operand can still trap.

Operands evaluate once, left to right. Integer literals on the right are checked
against the left operand's type. Mixed typed widths or signedness are rejected;
use explicit conversions when intentional. A destination record annotation does
not choose the operand type: `checkedAdd(1, 2)` uses int64 operands.
As with other expression builtins, ordinary functions or local callables using
these names shadow the builtins.

Result records can be returned, destructured, copied and composed with existing
array/record features. They do not allocate or own resources. Discarding a result
is allowed; callers must inspect overflow where their contract requires it.
Ordinary `+`, `-` and `*` retain their existing wrapping behavior.

These operations also support [compile-time result records](cpp-result-constants.md)
in module constants and pure array-bound expressions, with the same overflow
and wrapped-value contract.

The C++ backend uses Clang/GCC checked arithmetic intrinsics rather than first
performing a potentially undefined signed operation. No arbitrary-precision
runtime is included. Other native compiler families have no fallback in this
increment. The retained Go emitter rejects these KIR operations.

The [C++20 comparison](verification/scalar-overflow.md) exercises both fields
after releasing an input allocation. Clang and GCC tests compare each field
with a wider arithmetic result for all eight integer types. These operations
check numeric limits. Allocation bounds and pointer lifetimes require
separate checks.
