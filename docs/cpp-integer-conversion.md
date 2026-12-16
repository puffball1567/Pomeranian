# Checked and saturating integer conversion

`tryInteger<To>(value)` accepts integer inputs as well as its existing floating
inputs. Integer conversion succeeds only when the original mathematical value
fits the destination type; failure returns `{ok: false, value: To(0)}`.

`saturatingInteger<To>(value)` accepts integer inputs and returns a destination
scalar. It preserves representable values, clamps values below the destination
minimum to that minimum and clamps values above the maximum to that maximum.
It performs no narrowing cast before the bounds decision.

```ts
function result(): int64 {
  const checked = tryInteger<uint8>(int64(256))
  assert(!checked.ok && checked.value == uint8(0))
  assert(saturatingInteger<uint8>(int64(256)) == uint8(255))
  assert(saturatingInteger<uint8>(int64(-1)) == uint8(0))
  const answer = tryInteger<int8>(int64(42))
  assert(answer.ok)
  return int64(answer.value)
}
```

See the [runnable example](../examples/integer-conversion.kirsrc).

## Source and destination types

The supported integer types are `int8`, `int16`, `int32`, `int64`, `uint8`,
`uint16`, `uint32` and `uint64`, including transparent aliases. All 64
source/destination pairs support checked and saturating conversion. Signedness
is part of the comparison: a negative signed value never fits an unsigned type,
and a large uint64 is compared without first casting it to int64.

| Expression | Result |
| --- | --- |
| `tryInteger<int8>(int16(128))` | `{ok: false, value: int8(0)}` |
| `saturatingInteger<int8>(int16(128))` | `int8(127)` |
| `saturatingInteger<int8>(int16(-129))` | `int8(-128)` |
| `tryInteger<uint64>(int64(-1))` | `{ok: false, value: uint64(0)}` |
| `tryInteger<int64>(uint64(18446744073709551615))` | `{ok: false, value: int64(0)}` |
| `saturatingInteger<int64>(uint64(18446744073709551615))` | `int64(9223372036854775807)` |

Ordinary casts such as `uint8(value)` keep their existing wrapping conversion
contract. They are not replaced by checked or saturating behavior. Boolean,
string, aggregate, resource and pointer conversions are not introduced.

Source and destination generic parameters must independently carry `integer`,
`signedInteger` or `unsignedInteger` constraints. Since the destination need not
appear in the input parameter, pass explicit source-function type arguments
when inference cannot determine it:

```ts
function narrow<To extends integer, From extends integer>(value: From): To {
  return saturatingInteger<To>(value)
}

function result(): int64 {
  return int64(narrow<int8, int64>(42))
}
```

`number` and `comparable` constraints alone do not prove the integer property.
The existing explicit target syntax is retained; these intrinsics are not saved
as standalone function values. A source wrapper can provide a typed callable.

## Floating conversion compatibility

Existing floating `tryInteger` behavior is unchanged: finite values are
truncated toward zero and checked before conversion, with `{ok: false, value: 0}`
for nonfinite or out-of-range values. Integer sources use exact integer checks;
they do not round through floating point. `saturatingInteger` does not accept
floating inputs. A new integer KIR operation is used for each conversion policy;
existing floating KIR operations remain separate.

Module constants and fixed array bounds can use checked integer and
floating-point conversion or saturating conversion of integer inputs.
For example, `type Table = [tryInteger<uint8>(7.75).value]int64` defines a
seven-element array. NaN, infinity and values outside the destination range
produce the ordinary checked failure value. [Compile-time verification](verification/integer-layout-constants.md)

## Evaluation, allocation and target boundaries

Inputs run once and are staged with their KIR source type, independently of the
native type chosen for a literal spelling. C++20 signedness-aware range helpers
compare values before any destination cast. Successful checked results own an
ordinary scalar/record value; saturation returns a scalar. No dynamic error
object, reference counting or allocation is required by these operations.

The nonallocating source profile accepts the operations, retaining its explicit
two-field budget for checked records. Saturation needs no checked-result record.
This does not imply cross-target execution evidence or a worst-case instruction
time bound. Separate public C++ clients and selected C ABI wrappers use their
existing signature and export rules; general aggregate ABI support is unchanged.

Tests compare complete flags and values with handwritten Go `math/big` range
calculations. They cover all 64 type pairs, all 16-bit values narrowed to signed
and unsigned 8-bit destinations, all 8-bit values converted to every target,
independent generic parameters, side effects and existing floating boundaries.
See [executed verification](koichiro-compiler-verification.md),
[checked integer arithmetic](cpp-integer-safe.md) and
[the source progress report](cpp-source-progress.md).

## Comparing without converting

`cmpEqual`, `cmpNotEqual`, `cmpLess`, `cmpLessEqual`, `cmpGreater` and
`cmpGreaterEqual` compare mathematical values across signedness and width.
`fitsInteger<T>(value)` checks representability without converting or clamping
the input. Each returns `bool`. Both operands and any target must be fixed-width
integers or integer-constrained parameters. The calls also fold in module
constants. Ordinary comparison operators retain their existing rules.

```ts
const negativeFirst: bool = cmpLess(int32_t(-1), uint32_t(1));
const fits: bool = fitsInteger<uint8_t>(uint16_t(256));

function result(): int64_t {
  return negativeFirst && !fits ? 42 : 0;
}
```

Runtime comparisons evaluate each operand once, left to right, retaining both
types for C++20 template deduction. See the [test matrix](verification/llvm-integer-parity.md).
