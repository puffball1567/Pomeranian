# Low-level C++ parity audit

A low-level correspondence is verified for a stated type, operation and target
when independently written C++ produces the same observable behavior. The
comparison covers result types and values, writes to storage and arguments,
and native layout where those are part of the contract. A source rejection
test checks unsupported or invalid forms without executing the program.
Reading an inactive union member is generally undefined in C++. Pomeranian
diagnoses unguarded inactive reads before running a binary.

For per-function C17, C++20 and Pomeranian output and object-code comparisons,
see the [native integer verification record](verification/native-parity.md).
The [C++20 scalar measurements](verification/scalar-cpp20.md) cover signed
shifts, fixed-width arithmetic and checked array updates.

The [high-level API measurement](verification/api-cost.md) compares
runtime, allocated bytes, allocation counts and code size for a separate
set of workloads. Functional equality alone cannot establish equal cost.

## Open native semantics and ABI gaps

These items record differences in the current compiler and the intended
native behavior. The [native correspondence policy](pomeranian-target-policy.md#native-correspondence)
defines the acceptance criteria.

| Area | Current behavior | Native target |
| --- | --- | --- |
| Call conversions | The fixed-call path for one candidate can bypass numeric conversion ranking. Adding an overload can change whether the same conversion is accepted. | Use C++ viability and ranking for every candidate count. Reuse conversion analysis for initialization, assignment and return, including the rules specific to list-initialization. |
| Unscoped enums | Fixed-base enums have implicit integer conversions in supported scalar contexts. | Match the applicable C++ promotions, conversions and overload ranking. Cover fixed-base enums separately from enums with an inferred underlying type. |
| Constructor delegation | The frontend constructs a value and copies supported fields into the delegating constructor's storage. | Initialize the same native object. Verify ownership, identity and cleanup when a field is move-only. |
| Implicit base initialization | Some derived constructors require an explicit leading `super(...)` even when the base can be constructed with no arguments. | Use the accessible, unambiguous, non-deleted base default constructor when C++ would use it. |
| Math calls | Pomeranian elementary floating-point intrinsics have a typed floating-point interface. | Preserve native library overloads when mapping a function such as `std::sin`, including integer inputs. |
| C struct import and export | The import projection exchanges structural field values. The exported header and implementation agree on name-sorted structural fields. | Share a named native struct representation across imports and exports. Verify declaration order, native layout and pointer and by-value signatures with independent C declarations. |
| C boolean export | Booleans use a normalized `uint8_t` transport. | Provide native C and C++ boolean declarations for native interoperability, with an explicit compatibility boundary for the existing byte interface. |
| C allocation through `T **` | The owning-handle projection can discard the C status. | Preserve status and the output at a direct boundary and define ownership adoption from the API contract. |
| C bit-fields | Structural projections carry scalar values. A native bit-field can truncate the value during aggregate initialization. | Retain the declared bit width for direct native field access and verify its read, write and layout behavior. |

For C imports, count a direct native operation only when it preserves the
native declaration and observable behavior. A fixture can separately verify
the copy, writeback or lifetime contract of an adapter. See
[C imports and adapters](c-imports.md#native-bindings-and-adapters).

Integer promotions, literal types and undefined integer operations follow
C++, and a switch whose labels are all constants is emitted as a native
C++ `switch`; runtime case labels remain a documented
[extension](cpp-switch-joins.md#runtime-labels). See
[integer operators](cpp-integer-conversion.md#integer-operators-promotions-and-literals).

## C++ test references

The [integer comparison matrix](verification/llvm-integer-parity.md)
covers the six C++20 comparison utilities, representability checks and
invalid operands for the selected fixed-width types.


The [LLVM bit test matrix](verification/llvm-bit-parity.md) maps 11 libc++
test files and one Clang diagnostic file to executable Pomeranian cases.
The [source inventory](../examples/llvm-bit-parity/tests.json) pins the
LLVM release, file paths and hashes for this sample.

For each new family, pin the upstream revision and identify the individual
test files. Use Clang cases for language rules and diagnostics, and standard
library cases for API behavior. Record the input types, expected values,
observable side effects, accepted differences and remaining exclusions.
Keep compiler rejection cases separate from executable comparisons.
Publish the local case counts together with the compiler, library and target.
Use a separate handwritten implementation with matching operations for any
machine-code comparison. A mapped test file counts only toward the selected
inventory. Closing a language goal still requires its full acceptance criteria.

- LLVM libc++ checks the result and the final value of `expected` for successful
  and unsuccessful atomic exchanges. It also checks the default order, one
  and two explicit orders, and permits a matching weak exchange to fail
  spuriously. These patterns inform the atomic comparison matrix.
  [Strong exchange](https://raw.githubusercontent.com/llvm/llvm-project/main/libcxx/test/std/atomics/atomics.ref/compare_exchange_strong.pass.cpp)
  [Weak exchange](https://raw.githubusercontent.com/llvm/llvm-project/main/libcxx/test/std/atomics/atomics.ref/compare_exchange_weak.pass.cpp)
- LLVM libc++ checks the byte representation and round trips for `std::bit_cast`.
  Pomeranian compares positive and negative zero, subnormals, infinities,
  quiet NaNs with payloads, the largest finite values and both Boolean values.
  [Bit cast tests](https://codebrowser.dev/llvm/libcxx/test/std/numerics/bit/bit.cast/bit_cast.pass.cpp.html)
- Clang's constant-expression tests distinguish active and inactive union
  members. The Pomeranian rejection suite checks its active-member rules at
  the source level and compares defined union behavior in compiled code.
  [Clang constant-expression tests](https://llvm.googlesource.com/llvm-project/%2B/9e8706140440d79bb7040d5461e9d31ea75cc7bb/clang/test/SemaCXX/constant-expression-cxx11.cpp)

The local suite uses original handwritten C++ and covers the cases described
below. It uses Clang 14 with libstdc++ on Linux x86_64. The atomic comparison
checks single-threaded effects under the selected orders. Interthread ordering
requires separate tests.

## Correspondence inventory

The [version 14 inventory](cpp-pomeranian-correspondence.md) retains the 37
original low-level rows summarized below. Six meet the stated goals and
31 have an accepted subset. The [standards checklist](cpp-feature-milestones.md#standards-inventory)
adds 64 families covering C and C++ language rules and library facilities.
The new checks require separate evidence. The audit of the original rows
does not establish coverage of these additional goals.

| Rows | Audit scope |
| --- | --- |
| 6 scalar rows | Boolean and fixed-width integer types, plus the four classification and sign queries. The fixed-width type goal covers storage and signatures. Arithmetic is tracked separately. |
| 3 atomics, layout and union rows | The supported scope includes compare-exchange write-back, default atomic orders, selected `consume` combinations, Boolean bit representations and union member offsets. Native struct layout queries support indexed paths and the freestanding profile checks the queried integer and boolean aggregate against configured caps. |
| 3 arithmetic and numeric type rows | Fixed-width operator behavior and target-width aliases have accepted subsets. Native integral promotions and C++ nominal type distinctions in overloads remain open. |
| 3 control-flow rows | Conditionals, loops and switch have supported source forms. The source's condition types and accepted control-flow forms limit native correspondence. |
| 6 call and declaration rows | Functions, overloads, function pointers, lambda environments, templates and namespaces have scoped mappings. General C++ overload resolution, template forms and captures remain open. |
| 3 record, class and operator rows | Structural records, initialized native structs, implemented class forms and selected operator overloads have scoped mappings. Native structs support nested members, multidimensional arrays, numeric compound member assignments and direct by-value source calls. The freestanding build audits objects using bounded integer and boolean native struct values. External ABI remains open. |
| 2 compile-time and exception rows | Both have accepted source forms with restrictions on expressions and exception handling. |
| 6 interop rows | Native functions, classes, contracts, the C ABI, enums and header discovery cover selected declarations and reviewed contracts. Coverage varies by signature and ABI. |
| 1 MMIO row | The Linux x86_64 freestanding profile verifies volatile reads and writes for the supported widths against an explicit register map. Hardware ordering and DMA require separate evidence. |
| 4 lifetime and indirection rows | [Single inheritance](cpp-class-inheritance.md) with known receivers, [scoped destructors](cpp-class-destructors.md), [scalar references and single-object pointers](cpp-local-aliases.md) have verified subsets. |

Two separate native object comparisons confirmed source-level differences on
Linux x86_64:

| Case | Pomeranian | Handwritten C++ |
| --- | ---: | ---: |
| Byte offset of `tag` in a structural record declared as `{ tag: uint8, payload: uint64 }` and a C++ struct in the same declared order | 8 | 0 |
| Widened result of adding two `uint8` values, 250 and 10 | 4 | 260 |

Structural records use canonical field order. The native struct and scalar
union forms preserve declared member order. Pomeranian integer operators in this example
use the operand width, while C++ promotes the operands to `int` before adding.
Native integer promotion semantics remain open. The
[native struct profile](cpp-native-structs.md) covers the declared field
order, padding and alignment of initialized aggregates, including native
array member storage, nested offsets and by-value pass and return across source
modules.

## Verification

| Check | Result |
| --- | --- |
| Hosted native object linked with [handwritten C++](../examples/cpp-api-parity/reference.cpp) | 261 atomic cases and 114 bit-representation checks passed for each of `-O0` and `-O2`. The additional atomic case uses a fetch-add to verify that the desired operand's side effect occurs once, before compare-exchange. |
| Static rejections | Six atomic reference cases, including aliased and constant `expected`, a wrong-width operand and invalid memory orders. Eight native union cases, including invalid offset paths and reads of inactive members. |
| Freestanding workflows | The native scalar union and local atomics matched handwritten C++ at both optimization levels. The object inspection also reported zero undefined symbols. Tagged union and MMIO regressions passed. |
| AddressSanitizer and UndefinedBehaviorSanitizer | The hosted parity matrix passed at both optimization levels with no diagnostics. |
| Valgrind Memcheck | The hosted parity matrix passed at both optimization levels with zero errors and zero bytes in use at exit. Native union checks passed at both levels. |
| LeakSanitizer | The standalone run was blocked by the environment's ptrace restrictions. |

The selected checker was Kenbi **0.3.2**, built in release mode with Nim 2.2.10
from revision `3242919cbd74f5610d3ea1ecfc2cc7ffbbea4b1b`. The checker sources
were unchanged from the preceding verified revision. Checker SHA-256:
`18af2a9db4e19794ccc87f1858c4b5e2afdf7e82532c6bf7bdec1c4ebc09830c`.
The checker reported Ubuntu Clang 14.0.0-1ubuntu1.1. The loaded libclang
SHA-256 was `7d33f06ae903a2cdfada29672a0f19ae82353f7e0c6e74c66a21b1e4aba219c5`.
The frontend gate passed its positive control and reported zero Red findings
across 244 translation units, with ownership, bounds and initialization
enabled at file scope. The public compiler-command check also passed its Red
rejection controls.

To repeat the native comparison and obtain a JSON report, build the bundle
as described in [Getting started](getting-started.md) and run:

```sh
PYTHONDONTWRITEBYTECODE=1 python3 scripts/verify-workflow-commands.py \
  --driver build/pomeranian/pomec --koichiro /path/to/koichiro \
  --report build/cpp-parity-workflow.json
```
