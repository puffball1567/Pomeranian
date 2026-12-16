# C++20 integer comparison and range checks

The [inventory](../../examples/llvm-integer-parity/tests.json) pins eight
[LLVM libc++ test files](https://github.com/llvm/llvm-project/tree/llvmorg-14.0.0/libcxx/test/std/utilities/utility/utility.intcmp)
from `llvmorg-14.0.0`. All eight SHA-256 values matched during the
[recorded run](llvm-integer-parity.json). The local tests use original
[Pomeranian](../../examples/llvm-integer-parity/pairs.pome) and
[handwritten C++20](../../examples/llvm-integer-parity/reference.cpp) code.
They adapt boundary, signedness and invalid-input cases from that inventory.
The C++ reference ran with Clang 14.0.0 and the host libstdc++ on Linux
x86-64. These counts measure the local matrix, not upstream suite passes.

| Pomeranian | C++20 | Checks per profile |
| --- | --- | ---: |
| `cmpEqual(a, b)` | `std::cmp_equal` | 407,044 |
| `cmpNotEqual(a, b)` | `std::cmp_not_equal` | 407,044 |
| `cmpLess(a, b)` | `std::cmp_less` | 407,044 |
| `cmpLessEqual(a, b)` | `std::cmp_less_equal` | 407,044 |
| `cmpGreater(a, b)` | `std::cmp_greater` | 407,044 |
| `cmpGreaterEqual(a, b)` | `std::cmp_greater_equal` | 407,044 |
| `fitsInteger<B>(a)` and reverse | `std::in_range` | 814,088 |
| **Total** | | **3,256,352** |

The driver specializes one generic function for all 64 ordered pairs of
signed and unsigned 8-, 16-, 32- and 64-bit types. Each pair runs the
Cartesian product of both sample sets. Both 8-bit domains are exhaustive.
Wider types use endpoints, midpoint, nearby values, small integers and
representable neighbors of significant powers of two. Eight independent bits
carry the predicate results back to the C++ harness.

- All results matched at `-O0`, `-O2`, ASan with UBSan, standalone LSan and
  Valgrind. The last three profiles used `-O2`.
- Independent Python integer expectations checked 182 folded constants.
  The frontend rejected 42 invalid calls including booleans, floating values,
  wrong argument counts and invalid type arguments.
- An [observable call sequence](../../examples/llvm-integer-parity/order.pome)
  checked single evaluation in source order.
- The matrix excludes wider extensions, arbitrary class conversions, enum
  arguments and instruction-level equivalence.

Koichiro 0.4.3, release revision `c33e39689b158f3da297089602152d4f5363e67d`,
executable SHA-256 `1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`,
checked ownership, bounds and initialization before native compilation.
The frontend positive control passed. All 251 frontend translation units
had file-scope checks on all three axes, with 898 function-name entries and
zero Red findings. Koichiro reported 103 modeled memory functions and 26
verified in the frontend.
The generated and reference units had zero findings, zero unsafe vouches
and no modeled memory functions. See the [memory example](memory-policy.md)
for a separate test with actual allocation and release contracts.

## Reproduction

The workflow runs offline. A standalone run can also verify the upstream
hashes and run memory tools. Use a matching frontend beside the driver,
the pinned LLVM sources, and a host that can run LSan outside ptrace.

```sh
python3 -B scripts/verify_llvm_integers.py \
  --driver build/pomeranian/pomec \
  --koichiro build/koichiro-v0.4.3/koichiro \
  --llvm-source /path/to/llvm-project \
  --memory --lsan --report build/llvm-integer-parity.json
```
