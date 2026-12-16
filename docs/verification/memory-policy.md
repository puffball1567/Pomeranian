# Verifying explicit release and an encapsulated API

The [Pomeranian example](../../examples/memory-policy/main.pome) creates a
counter, lends it for an update and a read, and calls a user-defined
`release(owner)` function. The second counter is private to `sumPair`.
Both paths use the same allocator and release contract. The [handwritten
C++20 reference](../../examples/memory-policy/reference.cpp) uses `new`,
references and `delete`. In Pomeranian a Box owns the payload and the
consuming call releases it through a generated guard. Both programs print
`42`. This test covers explicit release of a Box, without exposing raw heap
pointers in Pomeranian.

## Static checks

[Recorded results](memory-policy.json) use Koichiro 0.4.3, release revision
`c33e39689b158f3da297089602152d4f5363e67d`, executable SHA-256
`1b3479ab3b8b4d202c4e419715898e6575cc9854b129e8a2ecb9515330a91008`.
Both translation units passed file-scope ownership, bounds and initialization
checks before compilation, with zero findings and zero unsafe vouches.

| Translation unit | Reported functions | Modeled memory functions | Verified |
| --- | ---: | ---: | ---: |
| Generated C++ | 39 | 17 | 17 |
| Handwritten C++ | 5 | 3 | 3 |

Koichiro saw and verified both generated `@borrows` implementations and the
payload helper's `@frees` implementation. The compiler infers the borrow modes
from KIR and preserves the mutable and const reference distinction in C++.
Consuming parameters receive no inferred borrow contract.

- The workflow checks that a read, an update and a second release after
  consumption fail KIR validation before producing an artifact.
- Two additional static controls on temporary copies of the generated C++
  confirmed that removing the borrow annotations yields `UNCONTRACTED_ESCAPE`
  and replacing the payload delete with a no-op yields `CONTRACT_NOT_HONORED`.
  Neither altered program was compiled or executed.

## Dynamic checks

Clang 14.0.0 on Linux x86-64 produced matching output for both implementations
under ASan with UBSan and under Valgrind at `-O0` and `-O2`. Standalone LSan
passed at `-O2` with non-PIE executables. An earlier PIE LSan run ended with
signal 11 without a diagnostic. Its cause remains undetermined.

| Valgrind profile | Allocations / frees per process | Bytes at exit | Errors |
| --- | ---: | ---: | ---: |
| Both programs, `-O0` | 4 / 4 | 0 | 0 |
| Both programs, `-O2` | 2 / 2 | 0 | 0 |

These are whole-process counts including runtime initialization. Optimization
can remove allocations. The unoptimized profile exercises the additional two
allocations. These results cover this example and these tool settings only.

## Reproduction

Use the matching frontend beside the driver. Run standalone LSan outside ptrace.

```sh
python3 -B scripts/verify_memory_policy.py \
  --driver build/pomeranian/pomec \
  --koichiro build/koichiro-v0.4.3/koichiro \
  --lsan --report build/memory-policy.json
```
