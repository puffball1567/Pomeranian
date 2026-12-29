# Typed floating numeric utilities

The following APIs accept `float32` or `float64` and return the same width.
They do not introduce JavaScript numbers, coercion or a dynamic math object.

| Source operation | Behavior |
| --- | --- |
| `abs(value)` | Absolute value; either signed zero becomes positive zero. |
| `floor(value)` | Round toward negative infinity. |
| `ceil(value)` | Round toward positive infinity. |
| `trunc(value)` | Discard the fractional part, toward zero. |
| `round(value)` | Round to the nearest integer-valued float, with halfway cases away from zero. |
| `min(first, ...)` | Smallest value; at least one argument. |
| `max(first, ...)` | Largest value; at least one argument. |

These are floating results, not integer conversions. Use `tryInteger<T>` when
an integer is required. `round(-0.5)` returns `-1.0`; this is deliberately not
JavaScript `Math.round`'s tie rule. Finite non-NaN results, including signed
zeros, follow the selected IEEE profile. NaN payload/sign propagation is not
specified. Infinities remain infinities except that `abs` removes their sign.
For sign transfer and adjacent representable values, see
[`copySign`, `nextAfter`, `nextUp` and `nextDown`](cpp-floating-neighbors.md).

```ts
const Snapped: float32 = floor(abs(float32(-12.75)));

function snap(value:float32):float32 {
  return max(0.0, min(round(value), 255));
}

function pixel(value:float64):int64 {
  const integer = tryInteger<int32>(floor(value));
  return integer.ok ? int64(integer.value) : -1;
}
```

## Elementary functions

These unary functions follow the corresponding C++ `<cmath>` overload at the
operand's width. Trigonometric arguments and inverse trigonometric results are
in radians.

| Family | Operations |
| --- | --- |
| Roots | `sqrt`, `cbrt` |
| Trigonometric | `sin`, `cos`, `tan`, `asin`, `acos`, `atan` |
| Hyperbolic | `sinh`, `cosh`, `tanh`, `asinh`, `acosh`, `atanh` |
| Exponential | `exp`, `exp2`, `expm1` |
| Logarithmic | `log`, `log2`, `log10`, `log1p` |

```ts
const Gain: float32 = exp2(float32(3));

function radius(distanceSquared: float64): float64 {
  return sqrt(distanceSquared);
}
```

An integer or `bool` argument selects the additional `<cmath>` overload
that converts it to `double` ([cmath.syn]/2). The result is `float64`, so
`sin(1)` and `sqrt(int32_t(49))` behave like the corresponding C++ calls.
The same rule applies to `floor`, `ceil`, `trunc` and `round`, whose
integer forms also return `float64`. `abs` with an integer argument is
rejected: C++ selects the integer `std::abs` overloads, which are not
provided here. An unscoped enum argument is rejected because C++ finds
no single best floating overload for it.

Under the supported IEEE environment, out-of-domain results can be NaN and
poles or overflow can produce infinities. For example, `sqrt(-1.0)` produces
NaN and `log(0.0)` produces negative infinity. Use `isNaN` and `isInfinite`
to test those results.

Constant expressions use the frontend host's `<cmath>` implementation.
Runtime expressions use the target's `<cmath>`. Different math libraries can
round approximated results differently even at the same floating width.

## Extrema, NaN and zero

Floating `min` and `max` propagate NaN if any argument is NaN. For zero ties,
`min(-0.0,+0.0)` is negative zero and `max(-0.0,+0.0)` is positive zero,
regardless of argument order. A single argument is returned unchanged.
All arguments are evaluated left-to-right, exactly once, even after a NaN is
observed. This is a documented high-level numeric contract; it is not an alias
for C++ `std::min`/`std::max` or NaN-suppressing `std::fmin`/`std::fmax`.
Native C++ APIs remain separately accessible through checked imports.

Typed operands must have one matching width. Integer variables and differently
typed floating variables require explicit conversions. Untyped integer and
floating literals use the concrete operand width, then a numeric contextual
type, otherwise `float64` when any floating literal is present (and the existing
`int64` default for all-integer literals). Literal overflow/underflow remains a
diagnostic. A floating literal is not silently converted to a typed integer.

Ordinary named functions and local callables take precedence over these
unqualified builtins. Builtins do not accept explicit generic type arguments.
Integer `min`/`max` behavior and constant folding remain supported; integer
`abs` and integer-returning rounding are not enabled by this feature.

## Implementation and boundaries

The unary operations lower to `float-math` KIR and typed `<cmath>` calls.
Extrema reuse numeric `minmax` KIR with sequential scalar temporaries and an
explicit NaN/signed-zero helper. Nested calls retain checked ownership modes;
staging a scalar result does not copy or extend the lifetime of its owner.
No allocation, reference count or manual memory operation is added.

Transient borrows end at each staged argument. Nested extrema and a final
consuming call can therefore follow earlier scalar observations of the same
owner. The checker still retains the strongest ownership use for the enclosing
expression and processes moved state in source order. Double consumption,
use after consumption, conflicting parameters within one call, mutation through
const owners and mutation while a lexical read-only reference is live remain
rejected. This does not relax the conservative alias rules for general enclosing
operators/calls that lack this dedicated staging analysis.

Aliases, fixed-array algorithms, synchronous callbacks, relative source modules,
native C++ functions and scalar C ABI wrappers compose. The unary operations
and extrema are supported in [module constants](cpp-floating-constants.md).
NaN/Infinity source identifiers, multi-argument elementary functions,
foreign FP environments and floating freestanding support remain separate work.
The existing IEEE and fast/finite-only-math guards still apply. No cross-target
execution or non-default trapping FP environment is promised by host tests.

`TestCPPFrontendFloatingMathDifferential` compares handwritten Go `math`
functions and builtin `min`/`max` at both widths. It observes exact bits for
non-NaNs and NaN classification separately, with all ordered pairs of explicit
IEEE cases, half-integer neighbors and seeded random bits. A base-11 mutation
trace checks ten calls, including operands after NaN and every unary operation.
Separate library/module, compiler-memory and rejection tests exercise the
integration. Executed tool modes and limitations are recorded in
[the verification log](koichiro-compiler-verification.md).

`TestCPPFrontendFloatingElementaryFunctions` compares module constants and
runtime calls with handwritten C++. For each width it covers 18 inputs,
including both signed zeros, subnormals, poles, overflow, infinities and NaN.
The comparison checks exact bits for every non-NaN result and classifies NaNs
without comparing payloads. The native driver reads input bits at runtime.
Compiler versions and executed modes are in the
[elementary function verification record](verification/floating-elementary.md).
