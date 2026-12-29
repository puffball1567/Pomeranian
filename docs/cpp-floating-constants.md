# Floating module constants

Explicitly typed module constants accept `float32` and `float64`, including
supported nested fixed arrays, records and tuples. Results are evaluated
before KIR emission and stored using exact integer bit representations.
Constants add no runtime global initialization or shared floating storage.

```ts
const RATE: float32 = 0.25;
const STEP: float32 = RATE * float32(4);
const NEGATIVE_ZERO: float64 = -0.0;
const SCALE: [2]float32 = [STEP, STEP + float32(1)];
const SIZE: int64 = isFinite(STEP) ? 2 : 0;
type Row = [SIZE]int64;

function result(): int64 {
  const values: Row = [20, 22];
  return signBit(NEGATIVE_ZERO) && SCALE[1] == float32(2)
    ? values[0] + values[1] : 0;
}
```

See the [runnable example](../examples/floating-constants.kirsrc).

## Supported evaluation

| Operation | Constant behavior |
| --- | --- |
| Finite decimal literals | Parse directly at the declared binary32/binary64 width. Out-of-range and nonzero literals rounded to zero are rejected. |
| Unary `+`, `-`; binary `+`, `-`, `*`, `/` | Round each source operation at its own width, without contraction across operations. |
| `==`, `!=`, `<`, `<=`, `>`, `>=` | Ordinary IEEE comparisons, including unordered NaNs and equal opposite-signed zeros. |
| `min`, `max` | Retain the floating width, propagate NaN, and choose negative/positive zero according to the operation. |
| `abs`, `floor`, `ceil`, `trunc`, `round` | Evaluate at the original width. `round` breaks ties away from zero. |
| [Unary elementary functions](cpp-floating-math.md#elementary-functions) | Evaluate with the frontend host's typed `<cmath>` overload. Approximation can differ from a different target math library. |
| `copySign`, `nextAfter`, `nextUp`, `nextDown` | Transfer the sign bit or step to an adjacent representable value at the original width. `nextAfter` returns the target for equal inputs, including opposite-signed zeros. |
| `float32(value)`, `float64(value)` | Convert fixed integers and matching/different floating widths. Integer rounding is resolved before conversion; narrowing handles overflow and underflow. |
| `tryInteger<To>(value)` | Truncate toward zero and return the checked result record. Nonfinite or out-of-range values yield the failure record. |
| `isFinite`, `isNaN`, `isInfinite`, `signBit` | Evaluate at the original floating width. |
| `bitCast<T>(value)` | Reinterpret same-width fixed integer/floating scalars. Explicit representation round trips preserve stored bits. |

Arithmetic may produce subnormal values, signed zero, infinities or NaNs even
though decimal literal syntax only accepts finite representable values.
There are no new `NaN` or `Infinity` source identifiers. Arithmetic/conversion
NaN payloads, signs and signaling/quiet encodings remain unspecified; programs
should use classification rather than compare those result bits.

Aggregate equality and element searches compare floating values, rather than
their stored bit encodings. Thus `[0.0] == [-0.0]` is true, and an aggregate
containing a NaN is unequal to itself. This follows the C++ value foundation;
it does not introduce JavaScript equality/coercion rules.

## Composition and limits

Exported/imported constants, aliases, function defaults, aggregate copies,
tuple transformations and supported pure shape expressions retain their
existing behavior. A floating calculation can produce an integer/boolean
constant used in an array extent. Integer-only freestanding output can use
floating module calculations that disappear before runtime KIR emission;
this does not establish a general freestanding floating runtime profile.

All branches remain type/dependency checked, while constant conditionals and
boolean operators evaluate only selected operands. A dormant runtime function
call remains an invalid module-constant dependency. Declared functions take
precedence over builtins of the same name and cannot be called in constant expressions.

The evaluator requires IEEE binary32/binary64, round-to-nearest and gradual
underflow, and rejects fast/finite-only compiler builds. Changing the floating
execution environment is outside this profile. Results are transported by
bits, so generated code does not reparse decimal renderings of the result.
Existing node/string budgets, parser limits and module dependency checks remain
in force.

Arbitrary user-defined constant functions, multi-argument elementary functions, byte-array bit casts,
complex/capability constants and native public constant storage remain outside
this folding subset. The corresponding supported runtime operations retain
their existing behavior.

[Floating constant verification](verification/floating-constants.md) and
[rounding and neighbor verification](verification/floating-math-constants.md).
