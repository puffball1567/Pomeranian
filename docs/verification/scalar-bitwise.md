# Fixed-width bitwise operations and scalar lifetimes

2026-12-15 · [Pomeranian](../../examples/scalar-bitwise/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-bitwise/reference.cpp) ·
[Independent arithmetic](../../scripts/scalar_lifetime_cases.py)

## Changes to the generated code

The [previous comparison](scalar-loop-exits.md) found one different
function body with allocations retained. Both versions of `loopPost`
occupied 115 bytes. Clang scheduled the generated XOR before the call to
delete and the handwritten XOR after it. The call's relocation offset
therefore differed as well.

A control run reproduced the [previous generated source hash](scalar-loop-regression.json)
and failed the new object comparison only for `retained/loopPost`.
Replacing just the XOR helper with a built-in operator matched the reference.
Changing only the AND or the addition left the difference in place.

For fixed-width integers, the emitter now uses C++ bitwise operators and
casts each result back to its declared width. This matters for expressions
such as `~flags[0]` when the element is a byte. C++ promotes the operand to
`int` before inversion. The cast preserves the low eight bits before any
comparison or widening conversion. Generic integer operations retain typed
helpers. Shifts and signed wrapping arithmetic retain their existing rules.

The new `signedMask` case exposed a second difference. With allocations
retained, Clang sign-extended the 16-bit result before delete in generated
code and after delete in the reference. Using compound assignments alone
left the 67-byte body unchanged. Expressing the widening conversion with
C++20 `static_cast` produced the same 65 bytes as the reference. The
emitter uses direct conversions between fixed-width integers and preserves
the separate reads used by Koichiro for modified contract parameters.

## Results

Clang 14 on Linux x86-64 produced identical function bodies for all 13
functions at O2 and at O2 with `-fno-builtin` to retain the allocation
calls. The comparison includes unlinked bytes, function-relative
relocations and any decoded vector constants. It makes no claim about
final link addresses, execution time or other toolchains.

| Suite | Results per implementation per profile | O2 matches | Retained matches |
| --- | ---: | ---: | ---: |
| [Scalar lifetimes](scalar-bitwise/lifetimes.json) | 19,068 | 7/7 | 7/7 |
| [Loop exits](scalar-bitwise/loop-exits.json) | 8,172 | 3/3 | 3/3 |
| [Bitwise operations](scalar-bitwise/bitwise.json) | 8,172 | 3/3 | 3/3 |

All 35,412 results matched handwritten C++ and independent arithmetic in
each profile. Each function received 2,724 input pairs. The harness also
rejected 16 distinct invalid lifetime examples before C++ emission.

| Function | Operation | O2 bytes each | Retained bytes each |
| --- | --- | ---: | ---: |
| `loopPost` | Counter update through a pointer and final XOR | 79 | 115 |
| `invertByte` | XOR and complement before widening a byte | 9 | 57 |
| `signedMask` | Clear and set bits in a signed 16-bit value | 16 | 65 |
| `mergeFlags` | Replace selected bits using a 32-bit mask | 14 | 64 |

The [emitter tests](../../kir/emit_cpp_bitwise_test.go) exercise five bitwise
operations on every input pair of both 8-bit types and boundary patterns
of the 16-, 32- and 64-bit types. They also check expression types at
compile time. Clang and GCC passed these checks with UBSan.

The [separate native parity suite](scalar-bitwise/native.json) matched
54,480 C++ results and 5,448 C import results per profile. All 20 C++
entries matched at O2. For `oddSum`, two relocations reference vector
constants. Both the instruction bytes and the constants matched. The
plain byte-only field stays unset for functions with relocations.

## Safety checks

Koichiro 0.4.4 ran before native compilation. The three scalar suites
enabled ownership, bounds, initialization and reference checks. Each
implementation had 13 of 13 modeled memory functions verified across
the three suites, with no findings or unsafe vouches. The separate
frontend gate checked 252 translation units in 12 groups, with zero Red
findings and 20 of 105 memory functions classified as verified.
Group boundaries limit visibility into other translation units.

The release checker was built from
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean comparison checkout at `2995bc50854f5ea1b600277452113af33947ac61`
also reports 0.4.4. Its per-axis coverage and interchange reporting
changes were reviewed separately from the release used here.

The scalar suites passed O0, O2, retained O2, ASan with UBSan, standalone
LSan and Valgrind Memcheck with full leak checking. The three memory
checks retained allocation calls. The native parity suite also passed
its sanitizer and Memcheck profiles.

## Reproduce

Use a matching frontend alongside the driver on a host where LSan can
inspect threads. The optional object check saves the report before
failing and identifies the profile and function for each difference.

```sh
for suite in lifetimes loop-exits bitwise; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver build/pomeranian/pomec --koichiro build/koichiro-v0.4.4/koichiro \
    --memory --lsan --require-object-match --suite "$suite" \
    --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py \
  --driver build/pomeranian/pomec --koichiro build/koichiro-v0.4.4/koichiro \
  --memory --lsan --require-native-match --report build/native.json
```
