# Local C++ references and pointers

Use a local alias to read or update the same scalar through multiple names.
This example returns `42`. The read through `view` observes all three updates.

```ts
function result(): int64 {
    let value = 38;
    let edit: CppRef<int64> = value;
    const view: CppRef<int64> = value;
    let next: CppRRef<int64> = move(value);
    const p: CppPtr<int64> = addressOf(value);
    edit++;
    next += 2;
    p[0]++;
    return view;
}
```

| Declaration | C++ binding | Effect |
| --- | --- | --- |
| `let edit: CppRef<T> = x` | `T&` | Writes update `x`. |
| `const view: CppRef<T> = x` | `const T&` | Reads observe later changes to `x`. |
| `let next: CppRRef<T> = move(x)` | `T&&` | Binds to `static_cast<T&&>(x)`. The name `next` is itself an lvalue. |
| `const p: CppPtr<T> = addressOf(x)` | `T* const` or `const T* const` | The address is fixed. The mutability of `x` determines whether `p[0]` is writable. |

Binding the rvalue reference alone does not move an object or clear its value.
The declarations require no heap allocation. Returning a scalar reads its
current value by copy. The managed `Ref<T>` API remains separate.

For a derived object, see [local base views](cpp-class-inheritance.md).
Those views have their own nominal type and escape checks.

## Current limits for scalar aliases

- Bind an initialized, named scalar local, by-value parameter or scalar
  reference of exactly the same type. Aliases follow lexical scope.
  Temporaries, owners and conversions that discard constness are rejected.
- A pointer to one scalar permits reads, assignments and updates through
  the literal index `[0]`. The address cannot be copied, captured, returned
  or rebound. Null pointers, offsets, array traversal and manual allocation
  are outside this subset.
- Reference parameters and returns, forwarding, temporary lifetime extension
  and overload selection by value category remain open.
- Functions with aliases cannot also declare or call parameter-invariant
  contracts, use scalar atomic storage or update a compare-exchange expected
  value by reference. Those analyses currently track individual names.

The compiler requires Koichiro for these declarations and adds file-wide
`@refcheck` alongside ownership, bounds and initialization checks. The
[KIR representation](kir.md#c-local-aliases) retains the binding kind.

## Verification

The [reference](../internal/cppfrontendtest/testdata/local_references) and
[pointer](../internal/cppfrontendtest/testdata/local_pointers) fixtures each
include an independent C++20 implementation. Each fixture matched all 768
input pairs (64 signed inputs and 12 bit patterns) under Clang 14 and GCC
11.4 on Linux x86_64. The generated programs passed UBSan, ASan with UBSan,
LSan and Valgrind Memcheck. The frontend also passed Memcheck when producing
KIR for both fixtures. The source tests rejected 24 invalid programs and
checked that a missing checker blocks C++ output.

| Checked input | Reported function-name entries | Memory functions | Verified | Red |
| --- | ---: | ---: | ---: | ---: |
| Frontend, 247 translation units | 881 | 99 | 27 | 0 |
| Generated reference fixture | 36 | 0 | 0 | 0 |
| Generated pointer fixture | 22 | 0 | 0 | 0 |

The frontend check covered ownership, bounds and initialization. Both
generated fixtures also enabled reference checks. Neither scalar fixture
contributed to the memory-function metric. Zero Red findings do not establish
complete lifetime coverage. The CLI checks passed and `pomec run` printed
`40` for the reference fixture and `42` for the pointer fixture.

Koichiro 0.4.3, commit `cde468df5460f4be1e9fcc75e49eac550a94c596`,
was built from a clean source archive with Nim 2.2.10 in release mode and
Ubuntu Clang 14.0.0. The checker SHA-256 was
`a895dd0461c21353b2110a779131e6b604fcd2c199c97d3c865e77f570e7a6fb`.
Relative to the [earlier 0.4.2 build](verification/control-ownership.md#checker-and-toolchain),
the checker tracks more moved-from class states and supports
`@valid_after_move`. These scalar fixtures require no such annotation.
The [0.4.3 release](verification/koichiro-v0.4.3.md) shares that source tree
and has the same [class reassignment issue](verification/koichiro-class-loop.md).

Run the targeted tests with Go 1.26.10 and Valgrind 3.18.1 available.

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendLocal(References|Pointers|Alias.*)$' -count=1 -v -timeout=25m
```
