# Early returns and scalar allocation in loops

2026-12-15 · [Pomeranian](../../examples/scalar-loop-exits/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-loop-exits/reference.cpp) ·
[Early return results](scalar-loop-exits.json) ·
[Seven-function regression results](scalar-loop-regression.json)

The [bitwise follow-up](scalar-bitwise.md) reproduces and resolves the
retained `loopPost` difference recorded below.

## Path coverage

Each implementation matched the [independent arithmetic model](../../scripts/scalar_lifetime_cases.py)
on 2,724 input pairs per function. This gives 8,172 results in the new suite
and 19,068 in the regression suite per implementation and build profile.
The five profiles were O0, O2, O2 with allocation retained, ASan with UBSan
and standalone LSan. Valgrind Memcheck 3.18.1 also passed with full leak
checking on both implementations. Memory checks used `-fno-builtin`.

The following counts classify the inputs using the source conditions.
They describe the paths exercised by the corpus, independently of any
branches removed by the optimizer. The last column excludes zero trips.

| Function | Zero trips | Returned inside the loop | Completed all iterations |
| --- | ---: | ---: | ---: |
| `findStep` | 451 | 1,383 | 890 |
| `nestedExit` | 697 | 1,078 | 949 |
| `skipOrFinish` | 451 | 1,743 | 530 |

- `findStep` returns a copied result after deleting the outer scalar.
- `nestedExit` releases an iteration-local scalar and a function-local
  scalar on the same return from the inner loop.
- `skipOrFinish` keeps two pointers on `continue`. The other arm releases
  one, then allocates a third scalar. Only the remaining owner belongs in
  the failure handler for that allocation.

The driver rejected 16 distinct invalid programs before emitting C++.
Both suites use the same rejection set. [KIR tests](../../kir/cpp_scalar_loop_exit_test.go)
also check both branch orders, nested jumps, reads after release and the
failure handler's exact cleanup list. Allocation failure was not forced.

## Clang object code

Clang 14 on Linux x86-64 produced the same function bytes as handwritten
C++ for all three new functions at O2. With `-fno-builtin` the unlinked
function bytes and function-relative relocation records also matched.

| Function | O2 bytes per implementation | O2 retained bytes per implementation |
| --- | ---: | ---: |
| `findStep` | 128 | 182 |
| `nestedExit` | 125 | 234 |
| `skipOrFinish` | 89 | 254 |

In a controlled comparison, moving the two counter declarations from
immediately before their loops into the C++ `for` headers let Clang elide
the outer allocation in `nestedExit`. The O2 function shrank from 242 to
125 bytes. With allocations retained it changed from 264 to 234 bytes.
The emitter uses this form for an initialized integer in a scope containing
only the declaration and the loop. Counters needed after the loop retain
their original scope.

Across both suites 10 of 10 O2 bodies and 9 of 10 retained bodies matched.
In the remaining retained function, `loopPost`, Clang scheduled the final
XOR before the call to delete in generated code and after it in handwritten
code. Both functions occupy 115 bytes. The [previous comparison](scalar-loops.md)
also recorded a smaller generated `loopNested`. The current version matches
the reference at 299 bytes at O2 and 395 bytes with allocation retained.
These measurements establish code shape for this compiler and target.
No execution timing was measured.

## Koichiro

Koichiro 0.4.4 ran before native compilation. For each suite the generated
code, handwritten reference and runner passed ownership, bounds,
initialization and reference checks without findings or unsafe vouches.
Koichiro verified all 10 modeled memory functions in each implementation.
The runners had no modeled memory functions. The separate whole-frontend
gate covered 252 translation units, with 26 of 105 memory functions
classified as verified and zero Red findings.

The selected release was `c7d83e383290f446916c45ff8b383e33d7d84fb3`,
executable SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The clean comparison checkout at `2995bc50854f5ea1b600277452113af33947ac61`
also reported version 0.4.4. Its per-axis function counts and interchange
coverage reporting were reviewed separately from the release used here.

## Reproduce

Place the matching frontend beside the driver and use a host where LSan
can inspect threads.

```sh
for suite in loop-exits lifetimes; do
  python3 -B scripts/verify-scalar-lifetimes.py \
    --driver build/pomeranian/pomec \
    --koichiro build/koichiro-v0.4.4/koichiro \
    --suite "$suite" --memory --lsan --report "build/scalar-$suite.json"
done
```
