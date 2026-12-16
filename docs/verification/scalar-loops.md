# Scalar allocation across loop iterations

2026-12-15 · [Source](../../examples/scalar-lifetimes/kernels.pome) ·
[Handwritten C++20](../../examples/scalar-lifetimes/reference.cpp) ·
[Raw results and hashes](scalar-loops.json)

The [follow-up comparison](scalar-loop-exits.md) repeats these tests
with native loop initializers and adds early returns.

## Behavior and code size

The [comparison](../../scripts/verify-scalar-lifetimes.py) exercises four
loop functions alongside the [three branch functions](scalar-lifetimes.md).
Each implementation returned the expected 19,068 values per profile
(7 functions × 2,724 input pairs). Both used the same runner. Independent
Python arithmetic checked the answers with 64-bit wrapping, including
zero iterations, large unsigned inputs and both loop jumps.

Clang 14 on Linux x86-64 produced the following function sizes in bytes.
Each pair lists generated C++ first, then handwritten C++. A match at O2
compares function bodies. With allocation retained via `-fno-builtin`, a
match also requires identical function-relative relocation records.

| Function | Behavior | O2 | Match | O2 retained | Match |
| --- | --- | ---: | :---: | ---: | :---: |
| `loopBorrow` | Read a pointer in the condition, update it and exit via break | 60 / 60 | yes | 120 / 120 | yes |
| `loopLocal` | Allocate inside the loop and release before continue or break | 65 / 65 | yes | 162 / 162 | yes |
| `loopNested` | Borrow the outer iteration's allocation inside another loop | 296 / 299 | no | 376 / 395 | no |
| `loopPost` | Update a pointee in the for header, including after continue | 79 / 79 | yes | 115 / 115 | no |

All three branch functions matched in both comparisons. In total 6 of 7
matched at O2 and 5 of 7 matched with allocation retained. Equal length
alone does not indicate identical instructions. These are object-code
measurements. Execution speed was not measured.

A controlled change to the unsigned unit increment in `loopLocal` reduced
the retained body from 175 to 162 bytes. With the addition helper and
assignment, Clang emitted separate counter updates for the continue and
ordinary paths. With native `++`, the paths shared the update. The emitter
uses native unit steps for unsigned counters with direct reads. Signed
arithmetic keeps its wrapping helpers.

## Safety checks

Before compilation, Koichiro 0.4.4 inspected the generated code, reference
and runner for ownership, bounds, initialization and references. It verified
7 of 7 modeled memory functions in each implementation. The runner had
none. There were no findings or unsafe vouches. The frontend passed
positive controls and ownership, bounds and initialization checks in
12 groups of 21 translation units. Those groups reported 19 verified
memory functions out of 105 and zero Red findings. The grouped analysis
has limited visibility across translation units.

The checker was built from release revision
`c7d83e383290f446916c45ff8b383e33d7d84fb3` with SHA-256
`0fff062f05d274a597e9982cc8b53522d897677daa25863652996ffda110f2c4`.
The comparison checkout at `54e4a134d3649c9085627cf2dab3eb0fce40be8d`
also reports 0.4.4. Its per-axis reporting changes and local coverage
report edits were reviewed separately and excluded from this run.

Eleven invalid source programs failed before C++ output. The five loop
cases cover deleting an entry owner, returning while it is live and
missing an iteration's release on fallthrough, break or continue.
[KIR tests](../../kir/cpp_scalar_loop_test.go) also check nested
ownership, aliases in the update and reverse cleanup on allocation failure.
No forced allocation failure was executed.

O0, O2, O2 with `-fno-builtin`, ASan with UBSan and standalone LSan
passed. Valgrind Memcheck 3.18.1 with full leak checking passed for both
implementations. All dynamic memory checks used `-fno-builtin`.

## Reproduce

Place the matching frontend beside the driver. Use a host where LSan can
inspect threads.

```sh
python3 -B scripts/verify-scalar-lifetimes.py \
  --driver build/pomeranian/pomec \
  --koichiro build/koichiro-v0.4.4/koichiro \
  --memory --lsan --report build/scalar-loops.json
```
