# Fixed arrays and byte order across scalar deletion

2026-12-16 · [Pomeranian](../../examples/scalar-bytes/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-bytes/reference.cpp) ·
[Independent calculations](../../scripts/scalar_lifetime_cases.py)

## Working with a copy

```ts
export c function copyBytes(x: uint64_t, y: uint64_t): uint64_t {
  const word: CppPtr<uint32_t> = new uint32_t(x as uint32_t);
  const original = toBytesLE(word[0]);
  let copy = original;
  copy[1] ^= y as uint8_t;
  delete word;
  return (fromBytesLE<uint32_t>(copy) as uint64_t) + (original[1] as uint64_t);
}
```

Both arrays contain independent copies. The final addition reads the
original second byte, so changing both arrays would change the result.
The suite also exercises signed decoding, mixed byte orders, constant
and computed indices, direct reads of temporary arrays, assignment and
compound updates. `twoWords` tests a fixed array of 32-bit elements.

The [isolated compilation results](scalar-bytes/gate-change.json) record
three driver builds with the same frontend and checker. The previous
driver rejected all ten examples in KIR. Allowing scalar arrays alone
enabled `twoWords`. Koichiro reported `LEAK` for the other nine functions
with immediately invoked lambdas in the allocation lifetime. Compilation
stopped before execution, so those diagnostics do not establish runtime
leaks. All ten examples now pass with explicit release.

The [evaluation order example](../../examples/scalar-bytes/order.pome)
also updates a byte at a runtime index. It checks an in-range index and
an index equal to the array length. The latter skips the write. Reads
of a temporary, its length and a nested conversion each evaluate the
input once. [Clang and GCC](scalar-bytes/order.json) produced the same
output at O0 and O2.

## Integer representation

The [C++ emitter](../../kir/byte_order_cpp.go) uses `std::bit_cast` when
the target has uniform byte order and the fixed array is trivially
copyable with the same size as the integer. If the requested byte order
differs, it reverses an unsigned word of the same width. The portable
path iterates over array elements and computes unsigned shift counts.
No pointer casts or alignment assumptions are needed.

The [width tests](../../kir/byte_order_cpp_test.go) compare both paths
against [base-256 division](../../kir/testdata/byte_order_cpp20.cpp).
For each path and compiler, 132,736 input visits cover all signed and
unsigned 8-bit and 16-bit values and selected points around powers of
two for 32-bit and 64-bit types. Both byte orders and cross-order decoding
passed under Clang and GCC with UBSan. The portable path was forced on
the same little-endian host. No big-endian or mixed-endian machine was used.

## Object comparison

The first nine functions passed the value comparison using portable
range loops. Two differed from handwritten C++ at the instruction level.
The [controlled comparison](scalar-bytes/lowering.json) records the
function sizes in bytes, text digests and relocation records before
and after enabling native conversion. The reference was unchanged.

| Function | Range O2 | Native O2 | Range retained | Native retained |
| --- | ---: | ---: | ---: | ---: |
| `replaceTag` | 36 | 17 | 83 | 62 |
| `copyBytes` | 31 | 37 | 82 | 98 |

The native path removed shifts and masks in `replaceTag`. In `copyBytes`
the range version was smaller. Both final bodies matched the handwritten
reference. The tenth function, `firstByte`, reads a temporary with a
constant subscript. Its body also matched. The comparison uses Clang 14
on Linux x86-64 and examines unlinked bytes, function-relative relocation
records and referenced vector constants. No elapsed times were measured.

## Regression results

Each function received 2,724 input pairs. Each implementation matched
157,992 expected values per profile. The scalar suites ran at O0, O2,
retained O2, ASan with UBSan, standalone LSan and Valgrind Memcheck with
full leak checking. Retained and memory profiles use `-fno-builtin` to
preserve allocation and release calls.

| Suite | Results per implementation per profile | O2 matches | Retained matches |
| --- | ---: | ---: | ---: |
| [Fixed arrays and byte order](scalar-bytes/bytes.json) | 27,240 | 10/10 | 10/10 |
| [Overflow arithmetic](scalar-bytes/overflow.json) | 27,240 | 10/10 | 10/10 |
| [Integer boundaries](scalar-bytes/boundaries.json) | 24,516 | 9/9 | 9/9 |
| [Transforms](scalar-bytes/transforms.json) | 16,344 | 6/6 | 6/6 |
| [Bounded operands](scalar-bytes/bounded.json) | 16,344 | 6/6 | 6/6 |
| [Arithmetic](scalar-bytes/arithmetic.json) | 10,896 | 4/4 | 4/4 |
| [Bitwise operations](scalar-bytes/bitwise.json) | 8,172 | 3/3 | 3/3 |
| [Scalar lifetimes](scalar-bytes/lifetimes.json) | 19,068 | 7/7 | 7/7 |
| [Loop exits](scalar-bytes/loop-exits.json) | 8,172 | 3/3 | 3/3 |

The [native suite](scalar-bytes/native.json) matched 54,480 C++ and
5,448 C import results per profile. All 20 C++ entries matched at O2
including the constants referenced by `oddSum`.

## Checker scope

Koichiro checked ownership, bounds, initialization and references before
native compilation. It verified 58 of 58 modeled memory functions in
each scalar implementation. The harness also rejected 16 invalid lifetime
cases. The [array lifetime tests](../../kir/cpp_scalar_array_test.go)
cover local aliases, missing release, invalid indices, access after
release, excluded element types and throwing calls.

The frontend check ran on 252 translation units in 12 groups of 21,
with zero Red findings and 20 of 105 modeled memory functions verified.
Group boundaries limit visibility across translation units.

The checker was Koichiro 0.4.4 from release revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The development checkout at `753a633fb86b90f8a18309693a18238fa058f076`
reported the same version. Changes to per-axis coverage and local work
on the IR interchange reader were reviewed separately. The verification
used the release executable throughout.

## Reproduce

Place the matching frontend beside the driver. Standalone LSan requires
thread inspection. The order example prints 16909060, 7, 5 and 42 on
separate lines.

```sh
set -e
driver=build/pomeranian/pomec
checker="$PWD/build/koichiro-v0.4.4/koichiro"
KIR_KOICHIRO="$checker" go test ./kir -run '^TestCPP(ByteOrder|ScalarArray)' -count=1
for compiler in clang++ g++; do
  for level in 0 2; do
    "$driver" run -koichiro "$checker" -cxx "$compiler" -O "$level" \
      examples/scalar-bytes/order.pome
  done
done
for suite in bytes overflow boundaries transforms bounded arithmetic bitwise lifetimes loop-exits; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver "$driver" --koichiro "$checker" --memory --lsan \
    --require-object-match --suite "$suite" --report "build/$suite.json"
done
python3 -B scripts/verify-native-parity.py \
  --driver "$driver" --koichiro "$checker" --memory --lsan \
  --require-native-match --report build/native.json
```
