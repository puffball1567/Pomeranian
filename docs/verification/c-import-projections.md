# C record, buffer and callback import verification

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

## C17 prototypes and arrays inside value records

Verified on 2026-12-22 with Clang 14.0.0 on Linux x86-64. The selected
Koichiro v0.5.2 release corresponds to revision
`e4a105bd9106d72494cb11da174cb71cbab6d902`. The development checkout
at `070792b7cd98a5fb473e41bffb7148c35b1d9bb2` includes additional
call-target and ownership changes. The checks below used the release binary.

| Artifact | SHA-256 |
| --- | --- |
| Koichiro | `5cf9206c5e4ad9d32830bdc1521ca8cb6b341217536ae4be75cc6c35599f84c4` |
| Development pomec | `63c057c7e4d716f2627d28ac8437325de5408c565cf2bdb2348a48ee7bf67634` |
| Native frontend | `c38388da246ba405f4530922b851e261703281f23ca1c4bf21864327b3660ee8` |

```sh
python3 -B scripts/verify-c-import-projections.py --driver "$pomec" --koichiro "$checker" --lsan
```

The [C17 fixture](../../internal/cppfrontendtest/testdata/c_record_arrays)
requires C17 in the C view of its header. A separately compiled C function
receives a record by value and changes a matrix element, a point coordinate
and a byte in its copy. Both callers check the original and returned values.
They also call a function with a subsequent `(void)` prototype and one
declared through a function typedef. Four invalid imports stopped during
checking. They cover an unspecified parameter list, a flexible member,
an array of pointers and a 272-element matrix exceeding the expansion limit.

| Fixture | C caller | Pomeranian caller | ASan, UBSan, LSan | Valgrind errors / bytes in use at exit |
| --- | ---: | ---: | --- | --- |
| Counted buffers and callbacks (C11) | 42 | 42 | Pass | 0 / 0 |
| Retained event queue (C11) | 42 | 42 | Pass | 0 / 0 |
| Record arrays and prototypes (C17) | 42 | 42 | Pass | 0 / 0 |

Koichiro checked the C implementation, reference caller and generated C++
before compilation. The instrumented runs included the C implementation and
the generated client at `-O2`. The comparisons check field values and copy
semantics. They make no assumption about shared record layout or padding.

On 2026-12-23 a separate frontend rebuild passed the Koichiro positive
control and the file-wide ownership, bounds and initialization checks on
all 256 translation units. Koichiro reported 110 memory functions, 26
verified and zero Red findings. The rebuilt frontend passed the record
array and writable buffer tests. All 108 top-level binding tests passed
in four groups with no skips. A KIR emission test also checked the order
of a status return and a nested record output with a two-dimensional array.

## C record bit-fields

Verified on Linux x86-64 with Clang 14.0.0 and the official Koichiro
v0.5.3 executable from revision `4a1d815257520f7e965d432ebc7e1bf2aefe0e8a`.
Its SHA-256 is
`62a23cf23860a177a84557e5d3db03d5a9f16e84fb6ffbd9d9972ea776833aba`.
The development checkout at `422b98a5e512286a56fabc84aaa4039671e4556b`
contains additional allocation and conditional-expression analysis changes.
Verification used the release executable.

The [bit-field fixture](../../internal/cppfrontendtest/testdata/c_record_bit_fields)
passes and returns a record containing an array of two C structs. The
handwritten C caller and Pomeranian caller test all 16 values of a four-bit
signed field and 32 unsigned inputs above the five-bit limit. They check
sign, unsigned truncation, booleans, an adjacent field and an ordinary
integer following the bit-fields. The C and C++ layout dumps agree on each
field position, the width-zero separator, size and alignment.

| Record | Size | Alignment |
| --- | ---: | ---: |
| `Reading` | 12 | 4 |
| `Frame` | 28 | 4 |

The C and Pomeranian callers both printed `42` after 32 comparisons.
Koichiro checked the C implementation, handwritten caller and generated
C++ before compilation. ASan, UBSan and LSan passed with the implementation
and generated caller instrumented. Valgrind reported zero errors and zero
bytes in use at exit. Const and eight-bit integer bit-fields were rejected
during import checking. The earlier buffer, retained callback and record
array fixtures passed the same runtime profiles.

The independent frontend rebuild passed the Koichiro positive control and
the complete 256-translation-unit gate, with zero Red findings. The rebuilt
frontend passed the record bit-field, record array and writable buffer tests.
All 109 C/C++ binding tests passed in four groups with no skips.

### Qualified fields and extended integer widths

The current fixture adds const bit-fields, a const typedef for a fixed array,
and signed and unsigned 8-, 16- and 64-bit declared types. It tests 32 inputs
in each of the original frame, nested envelope and compact record calls.
The caller checks by-value input isolation, signed values at the lower end of
the represented range and truncation of unsigned values. The adapter
initializes aggregates in native declaration order while taking inputs in
canonical KIR field order.

Clang 14 on Linux x86-64 reported matching C17 and C++20 field positions,
sizes and alignments. The new cases include both a one-byte record returned
by value and a 72-byte record with nested arrays.
The bit-field fixture also printed `42` when the implementation was compiled
separately with GCC 11.4.0 and linked into the generated Clang C++ caller.

| Record | Size | Alignment |
| --- | ---: | ---: |
| `CompactBits` | 1 | 1 |
| `ExtendedBits` | 32 | 8 |
| `Envelope` | 72 | 8 |

The official Koichiro v0.5.4 executable
(`cd5ec18429a617f4eb8e7e60f78c10de6af2665c`,
SHA-256 `b8f9575ba7643acbd6c71132e3e347c617b1e032f292ea22230cffa670ae77fe`)
checked the implementation, handwritten C caller and generated C++ before
compilation. Both callers printed `42`. ASan, UBSan, LSan and Valgrind passed
for all four C import fixtures. The script also rejected volatile bit-fields
and a header variant that introduces a nontrivial C++ record return.

The existing opaque handle test reports `UNCONTRACTED_ESCAPE` for the generated
`Node` constructor with Koichiro v0.5.4. The published Pomeranian v0.3.5 compiler
reproduces the same diagnostic when run with that checker.

## C anonymous record members

The [packet fixture](../../internal/cppfrontendtest/testdata/c_record_anonymous)
passes and returns a C17 aggregate with two levels of anonymous structs, a
one-member anonymous union, const fields, a fixed array declared through a
row typedef and an array of named records. The Pomeranian caller uses the
promoted field names and verifies that the by-value input retains its original
contents. The handwritten C caller and the generated caller both printed `42`.

The comparison used Linux x86-64, Clang 14.0.0, the checked v0.3.7 frontend
and the development Go driver. [Koichiro v0.6.0](koichiro-v0.6.0.md) checked
the C implementation, handwritten C caller and emitted C++ before native
compilation. ASan, UBSan, LSan and Valgrind passed. GCC and G++ 11.4.0 also
compiled the C reference and generated caller, and both printed `42`.
Binding discovery rejected an anonymous union with multiple alternative
members.

## Packed C record layout

The [packed record fixture](../../internal/cppfrontendtest/testdata/c_packed_records)
passes and returns a GNU-packed record and a record declared under
`#pragma pack(2)`. It checks by-value input isolation, a nested record, a
fixed array and unsigned boundary values.

| Record | Size | Alignment | Checked offsets |
| --- | ---: | ---: | --- |
| `PackedReading` | 9 | 1 | `serial` at 1, `items` at 5 |
| `PackedFrame` | 18 | 2 | `token` at 2, `reading` at 6, `trailer` at 16 |

On Linux x86-64 with the checked v0.3.7 frontend and development Go driver,
the handwritten C++ and generated callers both printed `42` when linked
against the separately compiled C implementation. Clang 14.0.0 and GCC/G++
11.4.0 matched. ASan, UBSan, LSan and Valgrind passed in the Clang run.
[Koichiro v0.6.0](koichiro-v0.6.0.md) checked the C implementation and C++
callers before native compilation.

The check command rejected a C++-only packing change on size. It separately
rejected a C++-only member reorder on offset. The reordered structure had the
same size and alignment as the C structure.

## Minimum extents of C array parameters

The [minimum extent fixture](../../internal/cppfrontendtest/testdata/c_static_array_minimum)
uses a C17 `[static (2U + 2U)]` declaration, an ordinary `[4]` declaration and
a redeclaration using a pointer. The C++ adapter sees compatible declarations
from the same header. A fixed input with four elements passes. A write to
three elements returns the configured failure value and leaves the C call
counter and buffer contents unchanged. A five-element input reaches C.
The handwritten C and Pomeranian callers both printed `42`.

On Linux x86-64 with Clang 14.0.0, the checked v0.3.7 frontend and the
development Go driver, [Koichiro v0.6.0](koichiro-v0.6.0.md) passed on the C
implementation, handwritten C caller and generated C++ before native
compilation. ASan, UBSan, LSan and Valgrind passed. Binding discovery
rejected an undersized fixed extent, a nullable buffer, a variable static
bound and an explicit pointer-to-array parameter.

The development frontend and driver also passed the full six-fixture matrix
on Linux x86-64 with the same checker and Clang 14.0.0. Every handwritten C
reference and generated caller printed `42`. ASan, UBSan, LSan and
Valgrind passed, and the existing const-destination and count-narrowing
regression tests passed.

```sh
python3 -B scripts/verify-c-import-projections.py \
  --driver "$pomec" --koichiro "$checker" --lsan
```

## Fixed C row pointers

The [fixed-row fixture](../../internal/cppfrontendtest/testdata/c_fixed_array_declarators)
compares an explicit pointer to a fixed row, an adjusted array parameter
with a C17 `static` minimum, a typedef row pointer with a native row count,
and a one-dimensional parameter that adjusts to a scalar pointer. The
handwritten C reference and Pomeranian caller both printed `42`. The adapter
initializes native C rows by value, so it uses the declared row width
without depending on the layout of the source array wrapper.

On Linux x86-64, the development driver and the checked v0.3.5 frontend passed
the comparison with Clang 14 under ASan, UBSan, LSan and Valgrind. GCC and
G++ 11.4 also compiled the fixture and matched the reference under UBSan.
[Koichiro v0.6.0](koichiro-v0.6.0.md) checked the C implementation, C
reference and generated C++ before compilation. The fixture rejected
short and oversized extents, dynamic row counts, byte-counted rows and
mutable row pointers before the call.

## Writable C row pointers

The [writable row fixture](../../internal/cppfrontendtest/testdata/c_writable_rows)
copies a two-by-three input into native C rows, calls a function with a
C17 `static 2` minimum and writes the rows back to the original mutable
array. The handwritten C and generated callers both printed `42`. They
checked the updated values after a success status of `0` and an error
status of `-7`, together with unchanged cells and the original snapshot.

Linux x86-64 verification used the development bundle, Clang 14 and
[Koichiro v0.6.0](koichiro-v0.6.0.md). The generated C++ and handwritten C
sources passed the checker before compilation. The writable rows and the
existing fixed-row, static-minimum and contiguous-buffer fixtures passed
ASan, UBSan, LSan and Valgrind. GCC and G++ 11.4 also matched the writable
row reference under UBSan. Negative cases cover short fixed extents,
out-of-range status values, byte counts, const or temporary destinations,
reads that overlap the writable argument and a C declaration with const rows.

## Direct C bindings and selected adapters

The [direct binding fixture](../../internal/cppfrontendtest/testdata/c_direct)
compares the default direct forms with the adapters that a project selects.
Its C implementation records each pointer it receives as an integer and
returns a stable index for each distinct address.

- Fixed rows: two arrays receive distinct indices and the same array receives
  the same index on a later call, so C observes the caller's storage. A
  writable row call changes the original array, and the address stays the
  same afterwards. The `copy-rows` adapter passes a different address for
  the same array and still copies writable rows back.
- Nullable buffer: an empty `Array<uint8_t>` passes null and a count of zero.
  Other arrays pass their own storage with a stable index. The
  `optional-record` adapter passes null for an absent record and the array
  for a present one.
- `T **` allocator: C returns status `-2` without a handle, status `1` with a
  handle and status `0` with a handle. Both results reach the caller.
  The C implementation declares the output with `@owns(*out)`.
- Retained callback: C stores a Pomeranian function pointer during
  registration and calls it after registration has returned.
- Explicit release: the program releases every live handle, and the C live
  count returns to zero.

The handwritten C caller performs the same checks and also prints `42`.
Separate programs stop before C observes a violation: a handle still live
at scope exit, a live handle replaced by assignment, a live handle passed as
a `T **` output and a nullable array shorter than its extent. Binding
discovery rejects `copy-rows` on a scalar buffer, `handle-result` without a
`T **` output, a release policy for an unknown handle type, an
`optional-record` adapter on a non-nullable buffer and nullable rows.

The existing handle fixture now selects the scope-release and handle-result
adapters and keeps its previous results under ASan and Valgrind.

On Linux x86-64 with Clang 14.0.0, libstdc++ and the development Go driver,
[Koichiro v0.6.0](koichiro-v0.6.0.md) (`koichiro` SHA-256
`c3cae4429b2ad6666c7594d640ce21d8eaa61c836cdec5769263bdfab715bdc8`) checked
the C implementation, the handwritten C caller and the generated C++ before
compilation, with no findings. The generated caller passed at `-O0` with
UBSan, under ASan and UBSan, and under Valgrind. The handle, retained
queue, fixed-row, writable buffer, static minimum and record fixtures passed
the same Go tests after selecting the adapters they rely on.

```sh
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(CDirect.*|CImports|CFixedArrayDeclarators|CWritableBuffers|RetainedCQueue)$' -count=1 -v
```
