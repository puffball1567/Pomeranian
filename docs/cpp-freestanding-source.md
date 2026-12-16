# Freestanding source profile

`kir-source -freestanding` selects a checked subset for C++ output.
Source functions can use fixed-width integers, booleans, local bindings,
direct calls, arithmetic, lexical blocks, conditionals, scalar value switches
and loops. Switch cases can use runtime scalar labels, nested switches,
fallthrough and loop control. Conditional expressions can select scalar or
bounded aggregate values lazily; fixed-width integer `min`/`max` are allowed.
Unsigned fixed-width bit counts, rotations, reversal, width/power-of-two queries,
checked and saturating integer arithmetic, and runtime assertions are also
available. Checked arithmetic returns `{overflow, value}` and therefore
requires `-freestanding-max-record-fields 2` or higher. Bit-ceiling overflow
and failed runtime assertions trap; the profile does not make them recoverable.
Local scalar [atomic operations](cpp-atomics.md#freestanding-atomics) require
always-lock-free storage on the selected target. Thread and signal fences and
the two atomic target traits are available. Compare-exchange requires a record
limit of at least two.
`sizeOf`, `alignOf` and `offsetOf` query target C++ layouts.
Their queried types must fit the configured array and record caps.
`staticAssert` checks constant and layout conditions during native
compilation. Equal-width integer/byte-array `bitCast` uses native byte order,
while `toBytesLE`/`toBytesBE` and `fromBytesLE`/`fromBytesBE` use explicit
byte order. `bitCast` also admits same-sized, padding-free integer aggregates,
including fixed multidimensional arrays and native structs. The operands
must fit the configured array and record caps. For aggregate casts, the
freestanding object uses local byte-copy routines when the target compiler
lowers a copy to a library call, and the build audits the object before
publishing it.
The compiler rejects string values, native binding catalogs, generics and
operations outside this subset, including dead functions.
The resulting KIR has no hosted memory metadata.

Fixed arrays are opt-in with `-freestanding-max-array-elements N`. Each
contiguous array chain may have at most `N` flattened element slots, including
nested arrays; a record occupies one slot at its array level. Values can be
copied, passed, returned, constructed from literals and accessed with checked indices;
rank-one elements can be assigned or updated with integer compound operators.
`len`, fixed-array `repeat`, `slice`, `flat` and fixed-shape `toSpliced` are supported.
Splice bounds use pure compile-time expressions; input, inserted values and
result all satisfy the same nonallocating type/cap checks, including empty
results and complete deletion. Value-based
`includes`, `indexOf` and `lastIndexOf` also accept bounded scalar/nested-array/
record elements, including optional `int64` relative starts. Input and needle
values must independently satisfy the same nonallocating profile and caps;
empty searches do not admit strings or callbacks. Search loops perform at most
the fixed input length's number of equality checks. They are not counted by
the source-loop iteration guard and do not establish a total execution bound.
Builder bounds
and flatten depth are [compile-time integer expressions](cpp-constant-bounds.md).
The cap applies to inputs and intermediate values as well as results; an empty
or small result cannot hide an over-budget or owned source. Generated builder
loops are bounded by the array shapes, not the source-loop iteration counter.
The default `N=0` rejects arrays. Owned values and
callbacks remain excluded.
This per-value element cap is not a bound on total stack use or execution time.

Records are separately opt-in with `-freestanding-max-record-fields N`.
The cap counts leaf scalar fields through nested records and array fields.
Records can be constructed, copied, passed, returned, read and updated through
field paths, including integer compound updates. The default `N=0` rejects
records. With both caps set, arrays of records and records with array fields
are admitted; nested field/index writes are checked.
Owned and callback fields remain excluded. These are per-value caps, not a
total stack budget.

Native `struct` types with fixed-width integer or boolean members support
layout queries, initialized locals, by-value direct calls, copies, and member
reads and assignments. Integer members also support compound assignments
and statement increments and decrements. They may contain nested native structs and fixed
arrays of supported members. Each array chain counts its flattened
element slots toward the array cap. The record cap counts scalar leaves
across elements, with one unit for each empty C++ struct.
An array member or a partially indexed row exposes its current extent through
`.length`, with the same runtime bounds checks as element access.
`offsetOf<Frame>(grid[1][2].axes[1])` selects a member inside a
multidimensional array. `offsetOf<Cell[2][3]>([1][2])` starts at a standalone
array. Both query forms are subject to the array and record caps. The C++
compiler resolves the offset during native translation, including at `-O0`.
[Native structs](cpp-native-structs.md)

Standalone fixed arrays of native structs also use these caps. A
`Cell[2][2]` with three scalar field units per cell needs an array cap of
4 and a record cap of 12. The record cap counts the scalar leaves of all
cells in the value. Indexed access passes a `std::array` buffer and its size
to a Koichiro-checked accessor with an explicit bound. The public build audits
the resulting ELF object on Linux x86-64. [Freestanding array verification](verification/freestanding-native-struct-arrays.md)

Native structs and fields can also request stronger alignment with
`alignas`. The target compiler determines the padding and offsets. With
`alignas(alignOf<T>())`, the referenced type must also fit the freestanding
array and record caps. Repeat `alignas(...)` to combine alignment requests.
The same caps apply to each referenced type.
[Alignment verification](verification/native-struct-alignment.md)

```ts
type Reading = struct { samples: uint16[3]; };

function measure(index: int64): uint64 {
  let reading: Reading = { samples: [10, 20] };
  reading.samples[index] = 42;
  return reading.samples[index] as uint64;
}

function result(): uint64 { return measure(1); }
```

This program needs an array cap of 3 and a record cap of 3. Partial
initialization fills the remaining elements with zero. Runtime indices are
checked before storage is accessed.

`-freestanding-max-call-depth N` bounds direct source-function call chains,
counting the starting function as one level. When set, the checker examines
every function, including otherwise unused functions, and rejects recursion
and chains longer than `N`. This does not bound loop iterations, compiler
helpers, native stack bytes or worst-case execution time. The default `N=0`
does not impose a call-depth limit.

`-freestanding-max-loop-iterations N` optionally caps entries into each source
loop body during one activation of that loop. The generated code traps before
entering the body for the `N+1`th time. A `continue` in a `for` loop still runs
its update and condition before the next body entry; a false final condition
does not consume a body entry. Nested loops have separate counters, and each
new activation resets its own counter. The default `N=0` adds no guard. This
cap does not bound work in a condition, update or body, or provide a total
execution-time/WCET guarantee.

Loop-budget regression tests execute the normal production code at the exact
cap. Excess-entry tests instead observe the injected guard's terminal action
through test-local KIR returns, preserving its condition, position and counter
without deliberately faulting a host process. The negative control moves the
exit test inside the loop body to detect an extra charge on the final check.
Native KIR `for` statements put the guard at body entry. Earlier KIR with
a validated `loopBodyStart` marker retains its original guard placement.
This does not change the production fail-stop policy; see the
[verification results](koichiro-compiler-verification.md#non-faulting-loop-budget-boundary-verification).

For example:

```ts
function Mix(x: int64): int64 {
  let n = int64(0);
  let value = x;
  while (n < 4) {
    if (n % 2 == 0) { value = value + 7; }
    else { value = value - 3; }
    n = n + 1;
  }
  return value;
}
function result(): int64 { return Mix(42); }
```

From the project directory, provide the path to a Koichiro-checked frontend:

```sh
go run -buildvcs=false ./tools/kir-source \
  -frontend <path-to-checked-frontend> -freestanding \
  -freestanding-max-array-elements 3 -emit cpp \
  program.kirsrc > program.cpp
```

Add `-freestanding-max-call-depth 4` to reject recursive or longer direct
source call chains during this build.
Add `-freestanding-max-loop-iterations 4` to trap before a fifth body entry
for each loop activation. This is a runtime guard, not a compile-time proof
that a loop terminates within four iterations.

For an ELF/x86-64 build of the example above, audit the actual relocatable
object before linking:

```sh
clang++ -std=c++20 -ffreestanding -fno-builtin -fno-stack-protector \
  -fstack-usage \
  -fno-exceptions -fno-rtti -O2 -c program.cpp -o program.o
go run -buildvcs=false ./tools/kir-audit \
  -machine EM_X86_64 -entry source_fn_1 \
  -stack-usage program.su -max-stack-frame-bytes 4096 program.o
```

`source_fn_1` is the exported `result` symbol for this two-function example;
use the actual entry symbol from the emitted KIR for other programs. The
auditor requires a relocatable ELF object of the declared machine, the global
entry function, no undefined symbols and no nonempty writable allocated
sections (including data, BSS and static-initializer arrays). It emits JSON
section-size evidence on success. With both stack options, it also checks
every compiler-reported function frame against a positive byte limit and
rejects dynamic or unrecognized stack-usage rows. Supply the `.su` sidecar
from the same target compilation as the audited object; `4096` is an example
budget, not a platform recommendation. This is a per-function static-frame
limit, not a bound on the sum along a call path or on interrupt/linked-object
stack use. `pomec build -c -freestanding` audits objects that use atomics or
native struct values before publication. The [fixed-address MMIO build](cpp-mmio.md) checks its register
map through Koichiro and audits the resulting object. Run the object audit for
other objects and for any external compilation of emitted C++ or assembly.
Linker scripts, total native stack use and worst-case execution time require
separate checks.

For record values, add `-freestanding-max-record-fields 3` and use a type
such as `type Point={x:int64,y:int64};`. For mixed values, both caps are
required; for example `type Bag={rows:[2]Point,bias:int64};` needs an array
cap of at least 2 and a record cap of at least 5.

Tagged scalar unions use two record slots for the tag and member storage.
Their checked read results also use two slots. [Tagged unions](cpp-tagged-unions.md)

The same options with `-emit kir` emit the checked IR. This profile emits a
C++ translation unit; the demonstrated scalar `result` uses a C ABI entry.
It does not emit an executable `main`, package firmware or select a board.
Library mode, executable wrapper mode and foreign binding catalogs are
rejected under `-freestanding`.

The source checker rules out implicit owned values in this subset. The target
build still has to compile with suitable freestanding flags and audit the
resulting object for target dependencies and static storage. The integration
test compiles one representative source program with Clang's freestanding
flags, audits its uninstrumented object and compares 203 inputs with
handwritten Go across
O0, O2, ASan/UBSan, LSan and Valgrind. Bounded-array, record, mixed-aggregate,
switch, conditional-selection, bit-operation, overflow-arithmetic and layout/
byte-conversion programs are checked the same way. Loop-limit regressions
check the boundary by replacing the generated trap with a test-only return
value before execution. The object-level results apply to the tested programs
and target toolchain.

The fuller freestanding build profile and target audit remain future work.
Automatic resource ownership, fixed-capacity strings, wider device protocols
and verified driver-facing pointer contracts are separate requirements.

## Indexed native layout verification

The Linux x86_64 fixture queries a native struct with a two-dimensional array
of records, scalar array fields and an array of empty structs. Its complete
type fits an array cap of 6 and a record cap of 35. It checks array strides
with `staticAssert` and returns six measurements through the scalar entry.
The hosted comparison decodes each measurement and checks it against
handwritten C++20.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/freestanding_native_layout/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/freestanding_native_layout/reference.cpp)
[Comparison driver](../internal/cppfrontendtest/testdata/freestanding_native_layout/driver.cpp)

| Check | Result |
| --- | --- |
| Layout parity | Clang 14.0.0 and GCC 11.4.0 matched at `-O0` and `-O2`. Size, alignment, indexed scalar offset, empty element offset, trailing field offset and empty struct size were 80, 8, 62, 70, 72 and 1 bytes. |
| Public compiler and ELF audit | `pomec emit -freestanding` and `pomec build -c -freestanding` accepted the source. The generated and handwritten ELF objects passed the audit at both levels with zero undefined symbols and zero bytes of writable static storage. |
| Optimized entry | Clang `-O2` produced an 11-byte text section that loads the packed constant and returns it. |
| Koichiro | All 245 frontend translation units and 851 reported function-name entries passed the gate in batches. The generated source, reference and hosted driver passed before compilation with zero Red findings and zero unsafe vouches. |
| ASan, UBSan and Valgrind | The comparison passed at both optimization levels. Valgrind reported zero errors and zero bytes in use at exit. |
| Standalone LeakSanitizer | The hosted comparison passed at both levels when rerun outside the sandbox's ptrace restrictions. |
| Cap rejections | The public build rejected array/record cap pairs `0/35`, `5/35`, `6/0` and `6/34` before producing an object. Source compiler tests also exercise empty types, a nested array exceeding its own cap, unsupported member types and the runtime value profile. |
| Regressions | All nine selected frontend test groups passed after running the full Koichiro gate in batches and reusing the verified frontend build. Focused KIR, source compiler and native build tests passed. |

Kenbi **0.3.2** reported Ubuntu Clang 14.0.0-1ubuntu1.1. The checker was
built with Nim 2.2.10 from committed revision
`603956a0a72ccd662d983b2fba41495101b2a48e`. Its binary SHA-256 was
`83a00c0c2b35e67a4a1b3a189053b313f9ae589ffc08fe5be792d7ef7b3aab0c`.
The checkout had an uncommitted reference-counting change and its regression
fixture. Verification used the committed source snapshot.
[Freestanding native layout tests](../internal/cppfrontendtest/freestanding_native_layout_test.go)

```sh
pomec build -c -freestanding -koichiro /path/to/koichiro \
  -freestanding-max-array-elements 6 -freestanding-max-record-fields 35 \
  -o layout.o internal/cppfrontendtest/testdata/freestanding_native_layout/main.pome
go run -buildvcs=false ./tools/kir-audit -machine EM_X86_64 -entry source_fn_0 layout.o
```

## Native struct value verification

The fixture initializes and copies a native struct with a two-dimensional
array of structs and a 48-byte scalar array. It passes and returns the
struct by value, writes through dynamic indices, reads a member of a
returned value, replaces an element, and checks that copies remain
independent. Its array cap is 48. Its record cap is 57, covering eight
leaves in the struct array, one scalar field and 48 byte elements.
[Pomeranian fixture](../internal/cppfrontendtest/testdata/freestanding_native_struct/main.pome)
[Handwritten C++](../internal/cppfrontendtest/testdata/freestanding_native_struct/reference.cpp)

| Check | Result |
| --- | --- |
| Value comparison | Clang 14.0.0 and GCC 11.4.0 both produced `58` in the comparison with handwritten C++20 at `-O0` and `-O2`. |
| Public compiler and ELF audit | `pomec emit` and `pomec build -c` accepted the freestanding fixture. The generated object passed at both optimization levels with zero undefined symbols and zero bytes of writable static storage. |
| Implicit byte operations | Clang's `-O0` object called its local `memset` and `memcpy` for the 58-byte struct. Both ELF symbols were local under Clang and GCC. Two independently generated objects linked together and passed the audit with both entry points present. |
| Koichiro | All 245 frontend translation units and 851 reported function-name entries passed in batches. The generated unit, handwritten reference and comparison driver passed with zero Red findings and zero unsafe vouches. The generated byte loops use checked counted-buffer contracts. |
| Memory checks | ASan, UBSan and Valgrind passed at both optimization levels in the hosted comparison. Valgrind reported zero errors and zero bytes in use at exit. Standalone LSan passed at both levels when run outside the sandbox's ptrace restrictions. |
| Rejections | The public build rejected array/record cap pairs `0/57`, `47/57`, `48/0` and `48/56` before producing an object. A native-build regression verifies that an audit failure preserves the previous output. |
| Regressions | Ten selected frontend test groups passed with the full frontend Koichiro gate run in batches and the verified frontend build reused. Source compiler, native build, CLI and coverage tests passed. |

The generated ELF translation unit supplies local byte loops for compiler
lowered `memset` and `memcpy` calls. The object audit rejects unresolved
dependencies, including any additional compiler-generated runtime calls.

Kenbi **0.3.2** reported Ubuntu Clang 14.0.0-1ubuntu1.1. The checker was
built with Nim 2.2.10 from committed revision
`603956a0a72ccd662d983b2fba41495101b2a48e`. Its binary SHA-256 was
`8dbacdd30666e14230bb77ceb7ba760c206e29b0d245ea523a1f2636c209167c`.
Verification used the committed snapshot of the checkout, which also
contained local reference-counting work.
[Freestanding native struct tests](../internal/cppfrontendtest/freestanding_native_struct_test.go)

```sh
pomec build -c -freestanding -koichiro /path/to/koichiro \
  -freestanding-max-array-elements 48 -freestanding-max-record-fields 57 \
  -o frame.o internal/cppfrontendtest/testdata/freestanding_native_struct/main.pome
go run -buildvcs=false ./tools/kir-audit -machine EM_X86_64 -entry source_fn_2 frame.o
```
