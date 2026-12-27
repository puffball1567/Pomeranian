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
contract for integer inputs and truncate floating inputs as described in
[implicit arithmetic conversions](#implicit-arithmetic-conversions). They are not replaced by checked or saturating behavior. Boolean,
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

## Integer operators, promotions and literals

Integer operators follow the C++20 type rules for the selected target.
Promotions, operand types and result types match the corresponding C++
operators. The generated code preserves the result on inputs where C++
defines it. The checks and fallbacks below cover inputs where C++ leaves
the result undefined.

### Integral promotion and the usual arithmetic conversions

The operands of unary `+`, `-` and `~`, and of binary arithmetic, bitwise,
shift and relational operators, undergo integral promotion
([conv.prom](https://timsong-cpp.github.io/cppwp/n4861/conv.prom)).
`bool` and every integer type narrower than `int`, including two operands
of the same narrow type, promote to `int`. Binary operators other than
shifts then apply the usual arithmetic conversions
([expr.arith.conv](https://timsong-cpp.github.io/cppwp/n4861/expr.arith.conv)):
after promotion, the first type present in the order `uint64_t`, `int64_t`,
`uint32_t`, `int32_t` is the operation type. A shift has the promoted type
of its left operand; its count is promoted separately
([expr.shift](https://timsong-cpp.github.io/cppwp/n4861/expr.shift)).

```ts
function result(): int64_t {
  const a: uint8_t = 200;
  const b: uint8_t = 100;
  const sum = a + b;            // int32_t 300
  const low = uint8_t(a + b);   // 44
  const inverted = ~a;          // int32_t -201
  const lt = int32_t(-1) < uint32_t(1); // false: -1 becomes 4294967295
  return int64_t(sum) + int64_t(low) + int64_t(inverted) + (lt ? 1 : 0);
}
```

The result type takes part in overload selection. For example,
`uint16_t(65535) + int8_t(1)` has type `int32_t`. `true + true` is the
`int32_t` value 2. Two `bool` operands of `==` or `!=` compare their values
directly, which is equivalent to comparing the promoted values.
[Unscoped C++ enum operands](cpp-native-enums.md#unscoped-enums) promote
from their underlying type.

A compound assignment `x op= y` computes `x op y` in the promoted operation
type and converts the result to the type of `x`
([expr.ass](https://timsong-cpp.github.io/cppwp/n4861/expr.ass)). For
`let c: uint8_t = 250`, `c += 10` stores 4. `x++` and `x--` behave as
`x += 1` and `x -= 1`. An array element or record field compound update
is performed at the element width. That gives the C++ result whenever the
operation type is the element type, for `&`, `|` and `^`, and for `+`, `-`
and `*` on narrow or unsigned elements. Other combinations, such as
`bytes[i] /= wide` with an `int64_t` operand, are rejected with a request
to convert the operand or write the assignment explicitly.

### Integer literal types

An integer literal has the first type in its
[lex.icon](https://timsong-cpp.github.io/cppwp/n4861/lex.icon) candidate
list that can represent its value. The suffixes `u`, `l`, `ul`, `ll` and
`ull` are accepted in either case and in either order of `u` and the
length suffix (`lL` and `lul` are invalid).

| Literal | Candidates |
| --- | --- |
| Decimal, no suffix | `int`, `long`, `long long` |
| Binary, octal or hexadecimal, no suffix | `int`, `unsigned int`, `long`, `unsigned long`, `long long`, `unsigned long long` |
| `u` | `unsigned int`, `unsigned long`, `unsigned long long` |
| `l` | `long`, `long long` (nondecimal: with the unsigned types after each) |
| `ul` | `unsigned long`, `unsigned long long` |
| `ll` | `long long` (nondecimal: then `unsigned long long`) |
| `ull` | `unsigned long long` |

The widths of `int`, `long` and `long long` come from the selected
[C++ data model](cpp-target-width.md#c-integer-data-models). Without a
data model the hosted Linux x86-64 target (LP64) is used. Every supported
model has a 32-bit `int` and a 64-bit `long long`; `long` is 64 bits under
LP64 and 32 bits under ILP32 and LLP64. Each candidate is represented by
the fixed-width type of the same width and signedness, so `long` and
`long long` both map to `int64_t` under LP64 and keep no separate type
identity.

| Literal | LP64 | LLP64 and ILP32 |
| --- | --- | --- |
| `7` | `int32_t` | `int32_t` |
| `3000000000` | `int64_t` | `int64_t` |
| `0xFFFFFFFF` | `uint32_t` | `uint32_t` |
| `0x100000000` | `int64_t` | `int64_t` |
| `7u` | `uint32_t` | `uint32_t` |
| `7l` | `int64_t` | `int32_t` |
| `7ul` | `uint64_t` | `uint32_t` |
| `7ll` | `int64_t` | `int64_t` |
| `0xFFFFFFFFFFFFFFFF` | `uint64_t` | `uint64_t` |

An unsuffixed decimal literal larger than the largest `long long` has no
standard type. As Clang and GCC do, it is accepted as `uint64_t`.

A literal without an integer destination has its own type: `let x = 7`
declares an `int32_t`. A minus sign is an operator applied to the typed
literal, so `-2147483648` has type `int64_t` and `-1u` is the `uint32_t`
value 4294967295. Operands of integer operators are typed independently
of the enclosing context, so `const x: int64_t = 1 << 40` shifts an `int`
and is rejected (see below); write `int64_t(1) << 40`. An integer literal
passed as a scalar argument retains its type through overload resolution,
then converts to the selected parameter type. A direct literal in an
initialization, assignment or return with an integer type is checked
against that type.

### Undefined operations

As in C++, signed overflow in `+`, `-`, `*` and unary `-`, a quotient that
is not representable (the minimum value divided by -1, which also makes
`%` undefined), and a negative shift count or one not less than the width
of the promoted left operand have undefined behavior
([expr.pre](https://timsong-cpp.github.io/cppwp/n4861/expr.pre),
[expr.mul](https://timsong-cpp.github.io/cppwp/n4861/expr.mul),
[expr.shift](https://timsong-cpp.github.io/cppwp/n4861/expr.shift)).
Unsigned arithmetic wraps modulo 2<sup>N</sup>, and C++20 defines left
shifts of negative signed values and arithmetic right shifts.

* **Constant evaluation.** Module constants, case labels, fixed array
  extents and static assertions are constant-evaluated. An operation with
  undefined behavior there is ill-formed
  ([expr.const](https://timsong-cpp.github.io/cppwp/n4861/expr.const)) and
  is rejected with `constant expression has undefined behavior`. The same
  diagnostic rejects any overflowing operation or invalid shift whose
  operands are all constants, even in a runtime context where a C++
  compiler only warns, and a constant shift count that is negative or not
  less than the promoted width of a runtime left operand. Division by a
  constant zero outside constant evaluation keeps its runtime trap.
* **Runtime operations.** Addition, subtraction, multiplication and
  unary negation use unsigned intermediates at the promoted width and
  convert back to the result type. Runtime overflow therefore retains
  the earlier modulo behavior. The division and shift checks stop the
  program for a zero
  divisor, the minimum value of `int32_t` or `int64_t` divided by -1 (for
  `/` and `%`), and a shift count that is negative or not less than the
  promoted width. The check is omitted when the divisor or count is a
  constant known to be valid. A valid C++ program never reaches these
  checks, so they do not change its meaning; they turn an input that is
  undefined in C++ into a deterministic stop.
* **Checker coverage.** Koichiro v0.6.0 checks ownership, bounds, locks,
  initialization, tagged unions and references; it has no arithmetic
  check. A probe with signed overflow, the minimum value divided by -1 and
  oversized and negative shift counts, in both constant and parameter
  forms, produced no findings. Code that cannot exclude these cases must
  establish the precondition itself, for example with
  [`checkedAdd`](cpp-integer-safe.md), `tryDiv` or an explicit range
  check, or use unsigned arithmetic for modular results.

### Migrating from fixed-width results

Earlier releases kept the type of two operands of the same type, defaulted
contextless literals to `int64_t` and defined wrapping results for signed
overflow, the minimum value divided by -1 and oversized shifts. Programs
that relied on these rules can change meaning:

| Earlier code | Earlier result | Current result | Keeps the earlier result |
| --- | --- | --- | --- |
| `uint8_t(200) + uint8_t(100)` | `uint8_t` 44 | `int32_t` 300 | `uint8_t(a + b)` |
| `~uint8_t(0)` | `uint8_t` 255 | `int32_t` -1 | `uint8_t(~a)` |
| `let n = 0` | `int64_t` | `int32_t` | `let n: int64_t = 0` |
| `const x: int64_t = 1 << 40` | 1099511627776 | rejected | `int64_t(1) << 40` |
| Runtime `int32_t` overflow in `a + b` | wraps | wraps | `int32_t(uint32_t(a) + uint32_t(b))` expresses the intent explicitly |
| `int32_t(-2147483648) / -1` | -2147483648 | stops the program | `tryDiv` or a guard |
| `x << n` on `int32_t` with `n` ≥ 32 | 0 | stops the program | test or mask the count |
| `x << 40` on `int32_t` | 0 | rejected | `int64_t(x) << 40` |

Conversions from an unsigned result to a signed type are defined modulo
2<sup>N</sup> in C++20, so computing in the unsigned type of the same width
and converting back reproduces the earlier wrapping arithmetic. A narrow
result that is assigned to a narrow variable is converted by the
initialization or assignment rules; an explicit conversion documents the
intent. Inferred locals, overload selection and the result types of
expressions on narrow operands are the most common places where an
existing program observes the change.

See the [test matrix and C++ comparisons](verification/integer-promotions.md).

## Implicit arithmetic conversions

Initializers with a declared type, simple assignments, returns to a declared
result type, field and element writes and by-value arguments follow C++
copy-initialization for arithmetic types. A fixed-width integer, `float`,
`double`, `bool` or unscoped enum value converts implicitly to any
fixed-width integer, `float`, `double` or `bool` target:

| Conversion | C++ rule | Result |
| --- | --- | --- |
| integer to integer | [conv.integral] | the value modulo 2^N of the target width |
| integer to floating | [conv.fpint]/2 | the nearest representable value |
| floating to floating | [conv.fpconv] | rounded to the target precision |
| floating to integer | [conv.fpint]/1 | truncated toward zero; traps when the truncated value does not fit or is NaN |
| arithmetic to `bool` | [conv.bool] | `false` for zero, otherwise `true` |
| `bool` to arithmetic | [conv.prom]/6, [conv.integral] | `0` or `1` |

```ts
function result(): int64_t {
  const low: uint8_t = int32_t(511);   // 255
  const whole: int32_t = -2.75;        // -2
  const exact: double = int64_t(3);    // 3.0
  const set: bool = int64_t(2);        // true
  return low + whole + int64_t(exact) + (set ? 1 : 0);
}
```

Explicit conversions such as `int32_t(1.5)` and `1.5 as int32_t` use the
same floating-integral rule. In C++ an out-of-range floating-integral
conversion has undefined behavior, so generated code checks the truncated
value against the destination range and traps instead of executing it.
`tryInteger` remains the nontrapping alternative.

Elements of typed array literals and fields of record literals with a
known record type are list-initialized, as in C++ aggregate initialization:
a conversion applies only if it is not narrowing ([dcl.init.list]/7).
`const xs: [2]int64_t = [int32_t(1), true]` is accepted, while
`[int64_t(1)]` or `[1.5]` for `[1]int32_t` is rejected. An integer literal
takes its element type from the context and is checked against that
type's range. Other constant expressions are judged by their type alone,
so a constant whose value would fit is still rejected when its type
narrows.

A compound assignment converts the result of its operation, as described
in [integral promotion](#integral-promotion-and-the-usual-arithmetic-conversions).
An arrow whose result type comes only from a callback context behaves like a
C++ lambda without a trailing return type: its returns are not converted to
that context, and function values never convert between function types.
Integers never convert implicitly to an enum. Overload ranking of these
conversions is described in [function overloads](cpp-module-overloads.md#numeric-arguments).
The [complete fixture](../internal/cppfrontendtest/testdata/implicit_conversions)
is compared with a handwritten C++ program.

## Comparing without converting

`cmpEqual`, `cmpNotEqual`, `cmpLess`, `cmpLessEqual`, `cmpGreater` and
`cmpGreaterEqual` compare mathematical values across signedness and width.
`fitsInteger<T>(value)` checks representability without converting or clamping
the input. Each returns `bool`. Both operands and any target must be fixed-width
integers or integer-constrained parameters. The calls also fold in module
constants. For example, `cmpLess(int32_t(-1), uint32_t(1))` returns true.

```ts
const negativeFirst: bool = cmpLess(int32_t(-1), uint32_t(1));
const fits: bool = fitsInteger<uint8_t>(uint16_t(256));

function result(): int64_t {
  return negativeFirst && !fits ? 42 : 0;
}
```

Runtime comparisons evaluate each operand once, left to right, retaining both
types for C++20 template deduction. See the [test matrix](verification/llvm-integer-parity.md).
