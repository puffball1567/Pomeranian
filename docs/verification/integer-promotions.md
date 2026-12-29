# Integer operators and promotions

## Scope

Integer operators follow the C++20 integral promotions, usual arithmetic
conversions, literal typing and undefined-behavior rules described in the
[source rules](../cpp-integer-conversion.md#integer-operators-promotions-and-literals).
The frontend records the conversions in KIR before overload selection on
the result. The emitter uses unsigned intermediates for arithmetic that
can overflow and retains the promoted result type.

The [type matrix](../../internal/cppfrontendtest/integer_promotion_test.go)
checks 64 ordered operand pairs through frontend generation and KIR
validation. Each addition must satisfy the declared return type. All 16
pairs of 8-bit and 16-bit operands, including the four same-type pairs,
produce `int32_t`.

## C++ rules on 2026-12-27

| Check | Cases |
| --- | --- |
| [C++ integer rules](../../internal/cppfrontendtest/testdata/cpp_integer_rules/main.pome) against a [handwritten reference](../../internal/cppfrontendtest/testdata/cpp_integer_rules/reference.cpp) | Same-type narrow promotion, unary `-` and `~`, `bool` arithmetic and compound assignment, scalar and element compound assignment, literal types for every base and suffix, mixed signedness, a constant-label switch with fallthrough |
| [Literal type table](../../internal/cppfrontendtest/cpp_integer_rules_test.go) | 25 spellings under no data model, LP64, LLP64 and ILP32, and five invalid suffixes or digits |
| [Undefined constants](../../internal/cppfrontendtest/cpp_integer_rules_test.go) | Signed overflow in module constants and literal operations, constant shift counts, the minimum value divided by -1, case labels, duplicate converted labels and rejected element updates, with six accepted controls |
| [Native switch emission](../../internal/cppfrontendtest/cpp_integer_rules_test.go) | Constant labels produce a C++ `switch` on the subject; runtime labels use the ordered search |
| [Integer operators](../../internal/cppfrontendtest/testdata/integer_operators/reference.cpp) | 203 inputs × 12 operations; the minimum value divided by -1 is guarded in the source and shift counts are masked below 64 |
| [KIR word matrix](../../kir/cpp_word_test.go) | Emitted `+`, `-`, `*` and negation for all eight widths under UBSan, including signed overflow boundaries |

The KIR differential tests that previously relied on defined wrapping
were changed to defined inputs: the array update oracle masks shift counts
below 32, the C ABI consumer excludes the maximum signed 32-bit and 64-bit
inputs to `x + 1`, the owned-scalar scenario combines values with `^`, and
the C++20 helper check divides the minimum value by -1 only for 8-bit and
16-bit operands, where the division takes place in `int`.

### Koichiro coverage of undefined operations

Koichiro v0.6.0 (executable SHA-256
`c3cae4429b2ad6666c7594d640ce21d8eaa61c836cdec5769263bdfab715bdc8`, see the
[build record](koichiro-v0.6.0.md)) has no arithmetic check. The
[probe](integer-promotions/undefined-probe.cpp) contains signed addition
and multiplication overflow, negation of the minimum value, division and
remainder of the minimum value by -1, and negative and oversized shift
counts, each with constant operands, plus parameter forms of addition,
division and shifts. Koichiro analyzed 11 functions with ownership, bounds
and initialization enabled and reported no findings:

```sh
build/koichiro-v0.6.0/koichiro --format=json \
  docs/verification/integer-promotions/undefined-probe.cpp -- -std=c++20
```

The frontend rejects the constant forms before code generation. At run
time, a zero divisor, the minimum value divided by -1 and invalid shift
counts stop the program; the
[trap tests](../../internal/cppfrontendtest/integer_operators_test.go)
cover each of them, including element compound shifts. Runtime `+`, `-`,
`*` and unary negation preserve their modulo result through unsigned
intermediates. Use checked operations or a range check when an overflow
must be reported.

To repeat the focused checks, run

```sh
go test -buildvcs=false -count=1 -timeout=60m -p 2 -parallel 2 ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(Koichiro|CPPIntegerRules|IntegerLiteralTypes|IntegerUndefinedConstants|NativeSwitchEmission|MixedIntegerPromotions|IntegerPromotionMatrix|SwitchPromotions|IntegerOperator.*|IntegerTraps|FixedWidth.*|DataModelDifferential|TargetWidthDifferential)$'
go test -buildvcs=false -count=1 -p 2 -parallel 2 ./kir \
  -run '^(TestCPPArithmetic.*|TestCPPBounded.*|TestCPP20FixedWidthHelpers|TestArrayUpdateForeignDifferential|TestCABIByteConsumer|TestOwnedScalarDifferentialAndNativeSafety)$'
```

Both focused runs passed with no skips on 2026-12-27 with Clang 14.0.0,
GCC 11.4.0 and Valgrind 3.18.1. The C++ rule fixture ran in the shared
native modes (Clang `-O0` and `-O2`, GCC, ASan with UBSan, Valgrind and
LSan) and matched its reference compiled with
`clang++ -std=c++20 -Wall -Wextra -Werror`. The frontend gate checked 256
translation units for ownership, bounds and initialization with no Red
findings.

## Earlier fixed-width rules

The following record describes the rules before this change, when two
operands of the same type kept their width, contextless literals were
`int64_t` and signed overflow, the minimum value divided by -1 and
oversized shifts had defined wrapping results.

### Native results on 2026-12-21

The generated programs matched the following independent C++20 references.
Counts refer to observations in a single run, without multiplying by compiler
or instrumentation mode.

| Program | Cases | Observations |
| --- | --- | ---: |
| [Mixed integer operations](../../internal/cppfrontendtest/testdata/integer_promotion/reference.cpp) | Overload selection, signedness, arithmetic, bitwise operations and comparisons | 16 |
| [Unscoped enums](../../internal/cppfrontendtest/testdata/unscoped_enums/operators.cpp) | Narrow signed and unsigned bases, unary operations, shifts, logical tests and unsigned wraparound | 11 |
| [Integer operators](../../internal/cppfrontendtest/testdata/integer_operators/reference.cpp) | 203 inputs × 12 operations | 2,436 |
| [Fixed widths](../../internal/cppfrontendtest/testdata/integer_operators/widths.cpp) | 229 inputs × 64 conversions and 8 arithmetic sequences per input | 16,488 |

For example, comparing signed 32-bit −1 with unsigned 32-bit 1 using
`<` returns false. Changing the left operand to signed 64-bit returns true.
The unsigned 16-bit enumerator 65535 plus 1 produces signed 32-bit 65536.
The frontend also rejected implicit narrowing of an addition result, arithmetic
on scoped enums and bitwise operations on unrelated enum types.

The references explicitly implement Pomeranian's defined behavior for
minimum signed value divided by −1, oversized shifts and wrapping arithmetic.
These cases test that contract. They cannot establish equivalence to undefined
C++ operations. The tests do not cover user-defined numeric conversions.

### Verification on 2026-12-21

The two focused runs passed 19 distinct frontend tests with no skips. The
generated programs passed Clang 14.0.0 at `-O0` and `-O2` and GCC 11.4.0 at
`-O2` with UBSan, Clang ASan with UBSan, standalone LSan and Valgrind
3.18.1 Memcheck. The enum and both integer matrix references ran in all
six modes. Clang compiled the mixed-integer reference once to obtain its
expected output. LSan's separate positive control detected the expected
32-byte leak. No tested client reported a leak or memory error.

The Koichiro positive control passed before native compilation. The frontend
gate checked 255 translation units for ownership, bounds and initialization.
It reported zero Red findings and classified 26 of 109 modeled memory
functions as verified. The gate also checked each generated client and its
reference before compilation. See the [checker build record](koichiro-v0.4.4.md)
for Koichiro v0.4.4, revision `c7d83e383290f446916c45ff8b383e33d7d84fb3`,
executable SHA-256 `0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.

To repeat the focused frontend checks with the configured checker, run

```sh
go test -buildvcs=false -count=1 -timeout=40m ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(Koichiro|FixedWidth.*|MixedIntegerPromotions|IntegerPromotionMatrix|UnscopedEnum.*|OverloadPromotion.*|SwitchPromotions|IntegerOperator.*|ScalarParityRejections|NativeEnumHeaders.*|NativeEnumsRejections|ComplexValuesRejections)$'
```
