# Fixed-width bit counts

For rotations and bit/byte reversal, see [bit transformations](cpp-bit-transform.md).

The C++ source frontend exposes five bit-count builtins.

| Builtin | Result | C++20 lowering |
| --- | --- | --- |
| `popcount(value)` | Number of set bits | `std::popcount` |
| `countLeadingZeros(value)` | Zero bits before the highest set bit | `std::countl_zero` |
| `countTrailingZeros(value)` | Zero bits after the lowest set bit | `std::countr_zero` |
| `countLeadingOnes(value)` | Consecutive set bits from the most significant bit | `std::countl_one` |
| `countTrailingOnes(value)` | Consecutive set bits from the least significant bit | `std::countr_one` |

Each takes one unsigned 8-, 16-, 32- or 64-bit integer and returns `int64_t`.
Transparent aliases, [unsigned generic parameters](cpp-generic-builtins.md)
and [scoped native enums](cpp-native-enums.md) are supported. Signed integers,
bare integer literals, booleans and aggregates are rejected. The zero counts
of zero and the one counts of an all-ones value equal the input width.

```ts
function result(): int64_t {
  const mask = uint8_t(0b11100101);
  const left = countLeadingOnes(mask);   // 3
  const right = countTrailingOnes(mask); // 1
  return left + right;
}
```

The argument is evaluated once. Existing conditional laziness, integer conversion
rules and trapping argument expressions remain intact. Builtins can be used in
aggregate fields, callbacks and discarded call statements. Ordinary module
functions and local callable bindings shadow these names; builtins are not
first-class function values themselves.

KIR represents these operations as `bit-count` with an `i64` result. The
compiler retains the input width in module constants and generated C++.
For example, the leading one count of `uint8_t(255)` is 8 and that of
`uint16_t(255)` is 0. See the [C++ comparison results](verification/llvm-bit-parity.md).

No allocation, manual memory management or platform-specific instruction is
introduced. Whether an instruction is emitted depends on the C++ compiler's
optimization and target flags. This does not assert constant-time behavior or
WCET bounds, and is not unrestricted native-intrinsic or arbitrary C++ access.
