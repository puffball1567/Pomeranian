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
