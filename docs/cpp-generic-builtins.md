# Numeric builtins in generic functions

The following existing builtins can be used with constrained type parameters.
No additional source syntax or KIR opcode is required.

| Builtins | Required constraint | Concrete types |
| --- | --- | --- |
| `min`, `max` | `integer`, `signedInteger`, `unsignedInteger`, `number` or `floating` | Eight fixed-width integers and float32/float64 |
| `abs`, `floor`, `ceil`, `trunc`, `round` | `floating` | float32/float64 |
| `isFinite`, `isNaN`, `isInfinite`, `signBit` | `floating` | float32/float64 |
| `popcount`, `countLeadingZeros`, `countTrailingZeros`, `countLeadingOnes`, `countTrailingOnes` | `unsignedInteger` | uint8/uint16/uint32/uint64 |

```ts
function bounds<T extends number>(left: T, right: T): [2]T {
  return [min(left, right), max(left, right)]
}

function rounded<T extends floating = float64>(value: T): T {
  return round(value)
}

function vacantBits<T extends unsignedInteger>(value: T): int64 {
  return countLeadingZeros(value) + countTrailingZeros(value)
}

function result(): int64 {
  const span = bounds(40, 42)
  return rounded(-0.5) == -1.0 ? span[1] : 0
}
```

An `ordered` parameter may be a string and is insufficient for numeric
`min/max`. A `number` parameter may be an integer and is insufficient for the
floating-only operations. An integer parameter may be signed and is
insufficient for unsigned bit counts. Declarations are checked universally,
even when unused or called only with a narrower concrete type.

## Semantics

Generic operations use the same rules as their concrete forms. `min/max`
require at least one matching typed operand. A single operand is copied;
multiple float operands propagate NaN by classification. Floating minimum
chooses negative zero when either equal-zero operand is negative; maximum
chooses positive zero when either is positive. Integer comparisons do not
change width or signedness.

`round` breaks halfway ties away from zero; it does not use JavaScript's
rounding convention. Abs/rounding operations preserve the existing floating
profile for infinities, NaNs, signed zeros and subnormals. Classification
observes the original operand, including the sign of zero and NaNs.
Bit counts retain the native source width: leading/trailing zero counts on
uint8 zero are both 8, and on uint64 zero are both 64.

Typed direct operands, default adapters, concrete contextual function values,
fixed-array results and source imports/re-exports compose normally. Generic
`min/max` do not infer a concrete width for an untyped literal such as
`min(value, 300)`; pass another typed parameter or operate after concrete
specialization. Builtin-specific type arguments and rest-array spreading are
not introduced. Existing guards on sibling effect trees with unresolved
generic values remain in force.

The C++ extrema helper selects integer comparison or the existing IEEE float
rules with `if constexpr`. An integer-only generic extrema module does not
acquire the floating fast-math profile guard. Number/floating declarations
retain that guard because they permit floating instantiation. Math,
classification and bit counts remain native C++ operations. These changes
add no runtime type dictionary, boxed numeric value or memory-management mode.

KIR validates these operations against the enclosing function's constraints;
the context-free entry points still reject unresolved parameters. Unrelated
classification/bit-count metadata is also rejected.
[Generic record signatures](cpp-generic-records.md) support constrained value
fields. [Generic numeric conversions](cpp-generic-conversions.md)
include checked float-to-integer conversion.
[Generic bit shape and transform operations](cpp-generic-bits.md) are described
separately.

## Verification

`TestCPPFrontendGenericBuiltins` compares 2,102 input groups across ten numeric
types with handwritten Go. Integer types expose 25 extrema/default results;
each float width exposes 27 results and four predicates; each unsigned width
also exposes ten bit-count/callback results. Inputs include signed/unsigned
boundaries, both zeros, NaNs, infinities, subnormals, half-integer ties and their
neighbors, and deterministic random patterns. Float NaN outputs are compared
by classification; every non-NaN result bit and every predicate is compared.

Separate handwritten Go trace models check min/max actuals and bit operands
as 123, five math calls followed by four predicates as 123456789, and zero
calls for unreached branches. The suite requests Clang O0/O2 UBSan, GCC UBSan,
ASan/UBSan, LSan subject to an independent runtime control, and full Valgrind.
Twenty accepted/rejected compiler inputs receive separate memory checks.
See [executed results](koichiro-compiler-verification.md).
