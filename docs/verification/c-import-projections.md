# C buffer and callback import verification

Verified on 2026-12-18 with Clang 14.0.0 on Linux x86-64. The checker was the official
Koichiro 0.4.4 executable from release commit
`c7d83e383290f446916c45ff8b383e33d7d84fb3`, SHA-256
`8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2`.
The development checkout `6ad5259df5cbccf4a309ab687491b37d20b8b694`
contains later coverage and loop updates, alongside local changes to C
lock analysis and IR reporting. Verification used the release executable.

The adapter fixture exercises independently counted buffers with counts
on either side of the pointer, a fixed buffer with no count parameter,
an empty dynamic buffer, a direct callback and a context callback.
The compiler validates the shape against the C declaration. The project
explicitly records the reviewed count and lifetime contract since Koichiro
0.4.4 does not expose it in the imported contract report.

A C++ client of the generated adapter passed ASan and UBSan when both the C
and C++ objects were instrumented. Valgrind reported zero errors and zero
bytes in use at exit. The test did not execute deliberate failure paths.

The single frontend scan reached its ten-minute deadline. Splitting the scan
into batches covered all 252 translation units before compilation, with
file-wide ownership, bounds and initialization enabled and zero Red findings.
The public-command tests used the following local build.

| Artifact | SHA-256 |
| --- | --- |
| pomec | `76409301bfae06ad13a148f9c10a6842d20bd87b7e2d0582794ea7cb113df386` |
| Pomeranian frontend | `034ea9230241378f8f3289cc189b7a69139788cecee6f165afeb7a0d51ad2216` |

The public CLI returned `42` for the new fixture and for the existing
handle, record and output-pointer fixture. Both sides of the new fixture
were instrumented for ASan and UBSan. The Valgrind run passed with full leak
checking. All seven negative cases stopped during checking. They cover
missing review, missing count parameter, overlapping projections,
retained callbacks, incompatible context, mismatched fixed extent and
missing ownership annotation. Binding discovery, KIR emission and related
Go tests also passed.

Reproduce using a checked `pomec` bundle and the pinned Koichiro executable.

```sh
python3 -B scripts/verify-c-import-projections.py --driver "$pomec" --koichiro "$checker"
```

## Nullable fixed buffers

Verified on 2026-12-19 with the official Koichiro 0.4.4 binary identified
above and Clang 14.0.0 on Linux x86-64. The local Koichiro checkout remains at
`6ad5259df5cbccf4a309ab687491b37d20b8b694` with additional uncommitted C and IR
changes. The native frontend came from the checked v0.3.4 build.

The generated adapter and handwritten C caller produced `42`. For both
counted and uncounted parameters, a present argument lent its two-element
array and an absent argument passed null. The counted function also observed
zero for the absent count. A nullable buffer without a fixed extent and a
wrong-length array were rejected before native compilation. The other
buffer and callback rejection cases still passed.

ASan, UBSan and LSan passed with both native objects instrumented. Valgrind
reported zero errors and zero bytes in use at exit. Use `--lsan` on hosts
where the leak sanitizer can run.

| Artifact | SHA-256 |
| --- | --- |
| Development pomec | `92586d3cd09376bb5f558836e425917afbba5072e30871869cf16238ba60124b` |
| Checked native frontend | `f6495089a038a3db4d78319abc962e1f73a2a02b3c7cee648909cf7b9c9632a7` |

## Byte counts and strided reads

Verified on 2026-12-19 with the official Koichiro 0.4.4 executable identified
above and Clang 14.0.0 on Linux x86-64. The local checker checkout was at
`6ad5259df5cbccf4a309ab687491b37d20b8b694`. Its post-release changes cover
loop increments on `continue` and check-coverage reporting. The checkout also
had uncommitted C lock-analysis and IR changes. This run used the release binary.

The generated adapter and independent handwritten C client both printed `42`.
The fixture checks byte counts for `uint16_t` storage, a packed layout with
zero stride, and a padded layout with an exact final row. Short and empty
buffers, invalid strides, zero or oversized dimensions and a count above the
native type's range return the declared status. A native call counter confirms
that the adapter rejected those inputs before calling C. The CLI also rejected
five invalid byte-count or layout declarations during checking.

Koichiro passed the C fixture, independent C caller and emitted C++. The
instrumented exit passed ASan, UBSan and LSan. Valgrind reported zero errors and
zero bytes in use at exit. The same verification script above runs this matrix.

| Artifact | SHA-256 |
| --- | --- |
| Development pomec | `0c3d9334a6f7c30c1f9ed8dea4da6464d515c7c4059389676d33f4a405a9a60f` |
| Installed v0.3.2 frontend | `669b0fdd91d3c21b199374580f263a59b71add2b75a7a8268ea499d4b71a74f8` |

## Retained callbacks, dependent handles and raster rendering

Verified on 2026-12-19 on Linux x86-64 with the same official Koichiro
0.4.4 executable and development checkout comparison as the strided read
test above. The compiler driver was built locally. The native frontend
was the installed v0.3.2 executable.

| Test | Handwritten C | Pomeranian | Rejected inputs |
| --- | ---: | ---: | ---: |
| Buffers and call-scoped callbacks | 42 | 42 | 14 |
| Retained events and dependent handles | 42 | 42 | 12 |
| CBSS raster draw commands | 1 | 1 | — |

The event test checks registration failure, FIFO ordering, overflow, queue
reuse, failure to unregister, successful removal, moving a subscribed owner
and a final callback during release. The C fixture counts live objects and
checks that views are released before their source. Negative cases cover
invalid queue contracts, early parent release or reassignment, a second live
child and escaping children.

The CBSS clients create a 32 × 32 raster, check the status for a short
buffer, publish a one-pixel update, register a canvas, draw and commit,
check delivery of a surface event, count raster commands and unregister.
The generated adapter rejects the short buffer before entering C. The
handwritten client checks the status returned directly by the library.

Koichiro checked the handwritten C clients, C fixture implementations and
generated C++ before native compilation. No Red findings were reported.
The retained and CBSS generated units reported 33 of 34 and 49 of 50
memory functions verified, respectively. The external CBSS shared library
was built separately with Nim ARC. Its internal implementation was outside
the scope of the Koichiro and sanitizer instrumentation.

All three generated clients passed ASan, UBSan and LSan. The two local C
fixture implementations were also instrumented. Valgrind reported zero
errors and zero bytes in use at exit for all three clients. The runs cover
serialized delivery with the documented C lifetime contracts.

| Artifact | SHA-256 |
| --- | --- |
| Development pomec | `b12cfb999d8261eb695e95631c2f3c27b54c7734556e80a6000f0a491dc6670e` |
| Installed v0.3.2 frontend | `669b0fdd91d3c21b199374580f263a59b71add2b75a7a8268ea499d4b71a74f8` |
| cbss.h | `3e6a0b412a6da05f1856302d128e2d4f73970790b2ac7ef626ef559a9b1f0e55` |
| libcbss.so | `96523db80f1d67ce68ee7643ac4e8b3a3d9ead0be956c191badfbb76500cd755` |

For the second command, provide a directory containing a matching
`cbss.h` and `libcbss.so`. The first command needs no CBSS installation.

```sh
python3 -B scripts/verify-c-import-projections.py --driver "$pomec" --koichiro "$checker" --lsan
python3 -B scripts/verify-c-import-projections.py --driver "$pomec" --koichiro "$checker" --lsan --cbss-dir "$cbss_dir"
```

## Writable fixed and dynamic arrays

Verified on 2026-12-19 with Clang 14.0.0 on Linux x86-64. The official
Koichiro 0.4.4 checker came from `c7d83e383290f446916c45ff8b383e33d7d84fb3`.
The development checkout at `6ad5259df5cbccf4a309ab687491b37d20b8b694`
included newer loop and coverage work and local C and IR changes. The
release binary checked all 253 frontend translation units in batches before
compilation. The first command above checked the C implementations, reference
callers and generated C++ before native compilation.

| Artifact | SHA-256 |
| --- | --- |
| Koichiro | `8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2` |
| Development pomec | `0572cb62ea8149619890806210d2ba80223ccdb356a561c9848706bec1eae161` |
| Native frontend | `247456e86f72d79c6e2655b077ed172d38aa85b1ed884407805140328f6a290b` |

Both the projection and retained-event fixtures printed `42` for the
handwritten C and Pomeranian callers. The projection fixture checked
in-place writes to a dynamic array, independence of a prior copy, null
with zero count, a four-byte update of two 16-bit elements and a padded
two-row write preserving the padding byte. Call counters confirmed that
a 288-element array with an 8-bit count and a six-byte layout over five
bytes of storage never reached C.

Ten additional rejection cases cover missing counts and statuses, a status
outside the result range, pointer qualification mismatches, constant and
temporary arrays of both shapes, and conflicting access to the destination.
Both fixtures passed ASan, UBSan and LSan. Valgrind reported zero errors
and zero bytes in use at exit for both generated clients. These checks
exercise the fixture contracts. External libraries must still respect the
supplied capacity and the call-scoped lifetime.
