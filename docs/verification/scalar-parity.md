# Scalar parity with C++20

## Object lock freedom and switch promotions

Verified on 2026-12-19 on Linux x86-64. The tests compare the same input
values in Pomeranian and handwritten C++20. The two return values below
encode the individual observations.

| Fixture | Handwritten C++ | Generated C++ | Observations |
| --- | ---: | ---: | --- |
| [Object lock freedom](../../internal/cppfrontendtest/testdata/atomic_lock_free) | 262143 | 262143 | The nine pairs of bits cover boolean and signed and unsigned 8-, 16-, 32- and 64-bit scalars. Each pair covers a local atomic reference and a shared object. |
| [Switch promotion](../../internal/cppfrontendtest/testdata/switch_promotion) | 255 | 255 | All eight branches matched. Labels outside the original byte or word range did not wrap. |

The lock-free result is target-specific. The Pomeranian client also checked
an empty handle and read each shared object through an alias after clearing
the original handle. This target exposes always-lock-free storage for all
tested types. The runtime fallback for targets without that guarantee
remains untested. The handwritten client links libatomic for the standard
library's runtime calls. The generated client needed no extra link flag.
A freestanding query on a local uint32_t produced an object with no
undefined symbols.

For both fixtures, Clang 14 at `-O0` and `-O2` and GCC at `-O2` produced
matching results. Both clients passed Clang ASan, UBSan and leak detection.
Valgrind on the Clang `-O2` binaries reported zero errors and zero bytes
in use at exit. A separate runtime label test observed two calls, one for
the subject and one for the first label. Fallthrough skipped the next label
expression. The compiler rejected ten new invalid inputs, fifteen switch
regressions and two mismatched constructor labels.

Koichiro checked the frontend in batches before compilation. The final
inventory contains 253 translation units, including the added promotion
unit. Rechecks covered changed units before recompilation. File-wide
ownership, bounds and initialization checks reported zero Red findings.
The generated lock-free program reported 8 of 8 memory functions verified.
The switch program reported no modeled memory functions. The native
comparisons used the public CLI and the [fixture sources](../../internal/cppfrontendtest/scalar_parity_test.go).
The frontend Go test binary was compiled separately. The full frontend
suite was outside this focused run.

The checker was the official Koichiro 0.4.4 release at
`c7d83e383290f446916c45ff8b383e33d7d84fb3`. The development checkout at
`6ad5259` had newer loop and coverage changes and uncommitted work on IR
and analysis. The release binary was used throughout.

| Artifact | SHA-256 |
| --- | --- |
| Koichiro | `8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2` |
| Development pomec | `564e204e60bf31c92116bc84cbe2866e01e73c7ed1d7d1260169a84f5f388713` |
| Native frontend | `e17bfafd582fb7ed00462405a9ad2627c75a5faacaa5c0c0f086d17b1dda52a2` |

## Numeric overload resolution

On 2026-12-19 the [fixed-parameter overload fixture](../../internal/cppfrontendtest/testdata/overload_numeric)
and its independent C++20 reference both returned `42` on Linux x86-64.
They check exact matches, signed and unsigned integer promotion, boolean
arguments, float-to-double promotion, integer narrowing, a two-argument
choice, an extension method, a constructor and an instance method.
The public compiler emitted C++ that matched the reference under Clang 14
at `-O0` and `-O2` and GCC at `-O2`. UBSan, ASan and LSan passed.
Valgrind reported zero errors and zero bytes in use at exit.

The frontend rejected four additional cases before emitting KIR. They
cover competing preferences across arguments, equal conversion ranks,
unchecked floating-to-integer conversion and unrelated types.

Koichiro 0.4.4 checked all 254 frontend translation units in batches
before compilation, followed by the handwritten and generated programs.
The generated program reported eight green memory functions, seven
verified, zero Red and zero unsafe vouches. The generated runtime helper
`kir_string_erase_byte` depended on the trusted `basic_string` boundary.
This comparison used the official release from
`c7d83e383290f446916c45ff8b383e33d7d84fb3`. The development checkout at
`6ad5259df5cbccf4a309ab687491b37d20b8b694` included subsequent loop and
coverage updates and local changes to C analysis and IR interchange.

| Artifact | SHA-256 |
| --- | --- |
| Koichiro | `8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2` |
| Development pomec | `908fde62255461438089c07a672394c1f3e514365fd6b429f8a384b680d15822` |
| Native frontend | `4ca789ed565981ff805318ee219bcf4e715f495e8b0c38f81770a1e7a034f059` |

Run the parity and diagnostic cases with the project checker installed.

```sh
go test -buildvcs=false -count=1 -timeout=60m ./internal/cppfrontendtest -run '^TestCPPFrontendOverloadPromotion'
```
