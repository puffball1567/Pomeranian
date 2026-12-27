# Native string-array and lock verification

The [local source archive](../source-distribution.md) requires full verification
of modeled memory functions in its smoke inputs. Passing the execution tests
alone does not establish that property.

## Environment

Linux x86-64, Go 1.26.10, Clang 14, C++20, libstdc++ and Valgrind 3.18.1.
The baseline was Pomeranian v0.3.4 (`8d8ca5533a175a38154b1d2c56cfd86a4d27d4ed`).
It was rebuilt with the same Go, Clang and Koichiro v0.5.2 as the candidate.
Rechecking the generated C++ with v0.4.4 isolates the effect of the checker
update from changes to the emitter.

| Koichiro | Revision | Executable SHA-256 |
| --- | --- | --- |
| v0.4.4 | `c7d83e383290f446916c45ff8b383e33d7d84fb3` | `8c1d0f093bb8d1ebe862e4565b459d8e862d09a659ebdcdd7daf22aaa45aa6d2` |
| v0.5.2 | `e4a105bd9106d72494cb11da174cb71cbab6d902` | `5cf9206c5e4ad9d32830bdc1521ca8cb6b341217536ae4be75cc6c35599f84c4` |

## What the checker verified

Koichiro checks ownership, bounds and initialization across the file. Its
`coverage.verified` counter additionally tracks whether modeled memory
functions depend on unverified callees. Neither the number of functions in
scope nor a zero Red count measures this dependency coverage.

| Generated native-strings | Functions in scope | Verified / modeled with v0.4.4 | Verified / modeled with v0.5.2 | Red | Local archive |
| --- | ---: | ---: | ---: | ---: | --- |
| v0.3.4 | 48 | 7/10 | 7/10 | 0 | Rejected |
| v0.3.5 candidate | 37 | 0/3 | 0/3 | 0 | Rejected |

The seven verified entries in the baseline were the constructor and methods
of the unused scalar owner: `kir_owned_scalar<T>`, `borrow`, `payload_equal`,
`read`, `swap`, `value_equal` and `write`. The candidate omits unused scalar
owner and reference classes. All four reports have the same three unresolved
entries, zero findings and no unsafe vouches.

Both rebuilt bundles passed all 18 execution checks against the handwritten
C++ reference. Quickstart, modules and native-strings printed `42` under
UBSan, ASan+UBSan and full Valgrind at O0 and O2. The native-strings
translation units had these SHA-256 digests.

| Compiler | Generated C++ SHA-256 |
| --- | --- |
| v0.3.4 | `61592477eb4f4cc8757073fa88d5ab3d876f1247be4b127fccb4557fd1dfb7ef` |
| v0.3.5 candidate | `60ccf30f299301f67f5e0bd3ac0c368c01e25b8259317ff8ba24ab18d4e693c0` |

The [native example](../../examples/native-string-arrays/main.kirsrc) has
three unresolved entries. The adapter header was also checked separately
with 24 of 24 modeled functions verified. That result does not automatically
prove calls in the generated translation unit.

| Entry | Operation | Evidence from v0.5.2 |
| --- | --- | --- |
| `kir_executable_0` | Construct a native owner in place | The blocker is `kir_native_owner`. Renaming the template in an analysis-only copy changed the blocker to the same new name. |
| `kir_executable_2` | Invoke the selected `replace_move` member through a typed member pointer | The checker reports an empty callee name. A direct call in a separate probe reported `replace_move` and remained unverified. |
| `kir_string_erase_byte` | Return an explicitly moved string | The blocker is `basic_string`. The sample does not call this helper. Returning the local directly in a probe removed one modeled entry without increasing the verified count. |

These probes were analyzed only. None served as release evidence or changed
the overload selected by the compiler.

## Repeated ownership transfers

The [Pomeranian fixture](../../examples/native-string-lifetimes/main.pome) and
[handwritten C++](../../examples/native-string-lifetimes/reference.cpp) use
two 64-byte strings. Each iteration constructs one owner, takes a snapshot,
replaces the payload and checks both the current value and the prior snapshot.
The owner count must return to zero on every iteration. After 1,024 iterations,
the constructor, move-construction and release counters must each equal 1,024.

All three programs printed `1024` at O0 and O2 with UBSan, ASan+UBSan,
standalone LSan and full Valgrind. Both optimization levels had the same
Valgrind counts, zero bytes in use at exit and zero reported errors.

| Program | Allocations | Frees | Total bytes allocated |
| --- | ---: | ---: | ---: |
| Handwritten C++ | 13,314 | 13,314 | 941,056 |
| v0.3.4 | 19,458 | 19,458 | 1,340,416 |
| v0.3.5 candidate | 19,458 | 19,458 | 1,340,416 |

The extra six allocations per iteration were reproducible in independent
O2 C++ controls. Materializing both operands as `Rows` in the comparison
of `owner.read()` and `replacement` raised the count to 17,410. Copying
only the two indexed strings using `std::string{input[i]}` raised it to
15,362. Combining both changes gave 19,458. These totals include process
startup and describe this fixture and standard library. They are not a
general runtime slowdown estimate.

## Follow-up on string comparisons and helper selection

A subsequent local driver build omitted the unused erase helper and
borrowed stable array and string operands for immediate comparisons.
It retained the snapshot of the array returned by the native method.
The native-strings unit had SHA-256
`532077d48df90c6a4902370228a8dea9445d583fca04e6b8bdba3239b1e9c7b2`.
Koichiro v0.5.2 (revision and binary above) reported 33 functions, 0/2
modeled functions verified and zero Red. The owner constructor and
member-pointer call remain unresolved. This check of generated code
does not qualify a distribution archive.

For 1,024 iterations, Valgrind at both O0 and O2 counted 15,362 allocations
and 15,362 frees (1,074,176 bytes), down by 4,096 allocations from the
candidate. The handwritten control still used 13,314 allocations. The
native-strings program, lifetime fixture and handwritten lifetime control
passed UBSan, ASan+UBSan and Valgrind at both levels and standalone LSan
at O2. All six Valgrind runs reported zero errors and zero bytes in use
at exit.

## Native lock contracts

The native lock and hand-off command suites exercise the checked adapter,
generated executable and handwritten reference. In the guard profile an
automatic local can be proven unshared. An additional checker-only copy with
static storage tests the declared guard under sharing. Access after unlock
must fail, as must removing the expected diagnostic from the negative report.
The hand-off profile binds the scalar payload to the record's mutex. The
generated program must retain automatic storage and the original lock order.

With Koichiro v0.5.2 the generated units covered all 23 and 27 functions
respectively on the ownership, bounds, initialization and locks axes. Both
verified 1/1 modeled memory functions and printed `42`. The suites rejected
11 and 12 negative cases respectively, including missing checker evidence.
ASan+UBSan and full Valgrind passed at O0 and O2. Standalone LSan passed at O2.

## Regression scope

The candidate bootstrap checked 256 frontend translation units before
compilation. Koichiro reported 110 modeled memory functions, 26 verified
and zero Red for the frontend. These counts are independent of the
generated examples.

The Go 1.26.10 CI package list passed locally (34 packages), as did
`go vet` on that list, KIR and the frontend tests. The KIR run passed
966 top-level tests, the distribution packages passed seven, and the
focused frontend run passed 16, with no skips in those runs. The frontend
selection covered the checker gate, native string arrays, string updates
and append allocations. It did not cover every frontend feature.
A separate set of 16 tests covering lock imports, archive acceptance,
scalar references and Box contracts passed with Go 1.23.12 and 1.26.10.
This set included a reference-only emission test added after the KIR run.

## Reproduction

Follow the [bootstrap and smoke commands](../source-distribution.md#create-a-candidate)
for each source tree, with separate output directories. To inspect the individual
flows, use the corresponding bundle and match the emitted C++ SHA-256 against
`examples[].cppSHA256` in the smoke report. Set `bundle`, `checker` and `work`
to absolute paths for the bundle, checker and a fresh scratch directory.

```sh
native=examples/native-string-arrays
"$bundle/pomeranian-bindings" -plan "$native/selections.json" -I "$native" > "$work/bindings.json"
"$bundle/pomec" -koichiro "$checker" -I "$native" -cpp-bindings "$work/bindings.json" \
  -executable "$native/main.kirsrc" > "$work/native.cpp"
sha256sum "$work/native.cpp"
"$checker" --format=json "$work/native.cpp" -- -std=c++20 -I"$native" > "$work/check.json"
KIR_KOICHIRO="$checker" go test -buildvcs=false -count=1 -timeout=60m \
  ./internal/cppfrontendtest -run '^TestCPPFrontendNativeStringArrays'
```

The lifetime fixture is included in the candidate tree. For the lock suites,
run `scripts/verify-koichiro-native-locks.py` and
`scripts/verify-koichiro-lock-handoff.py` with `--driver`, `--koichiro`,
`--koichiro-revision` and separate `--report` paths.
