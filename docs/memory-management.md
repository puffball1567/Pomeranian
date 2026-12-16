# Memory management and native-safety policy

## Pomeranian

The programmer chooses a storage and lifetime strategy. Low-level code may
manage memory manually. An API that acquires storage must define its allocator,
the owner, how ownership can move, how long borrowers remain valid, and which
operation releases it. Each path, including early return and failure, must
release the allocation exactly once or transfer that obligation. The compiler
must preserve the selected strategy without inserting a universal allocator,
collector, reference count or implicit release on normal scope exit.

A high-level API implements that contract internally using low-level operations.
It can use scoped C++ destruction, move-only values or explicit cleanup. Callers
need only observe its public contract. For example, a function returning a value
can consume and release its internal Box before returning. A function returning
an owner transfers responsibility to the caller. Changing the language policy
does not remove destructors from existing types or permit freeing a borrow.

### What is checked today

- `pomec` validates KIR and runs Koichiro on generated C++ before native
  compilation. The gate applies to both layers. A Red finding or a failed
  checker stops the build. Koichiro runs at build time and never frees storage
  at run time.
- A [consuming parameter](source-koichiro-annotations.md) with `// @frees(owner)`
  marks the release contract for a supported Box. The caller can choose the
  release point by calling that function. Its parameter is destroyed by C++
  scope exit. KIR rejects subsequent reads, writes and repeat releases of
  the consumed Box.
  For read-only and mutable Box borrows the backend generates `@borrows`.
  See the [executable example](../examples/memory-policy/main.pome) and
  [verification record](verification/memory-policy.md).
- [Explicit scalar allocation](cpp-local-aliases.md#explicit-scalar-allocation)
  uses a local `CppPtr<T>` initialized by `new T(value)`. Each normal path
  must execute `delete` exactly once before leaving the declaring block.
  KIR tracks each pointer across nested blocks and requires continuing
  branches to agree on which pointers remain live. If a later allocation
  throws, the generated exception handler releases earlier live scalars
  before termination. See the [verification record](verification/scalar-lifetimes.md).
  Every loop entry owner must survive ordinary iteration, `continue` and
  `break`. Iteration-local allocations must be released before leaving their
  scope. An early return must release all live allocations, including those
  outside the loop. See [scalar loop verification](verification/scalar-loops.md)
  and [early returns](verification/scalar-loop-exits.md).
  A pointer borrowed from another owner cannot be deleted. Array allocation, arbitrary
  pointer deletion and custom allocator selection remain outside this form.
  Native libraries may manage their own
  storage. A declaration or trusted import does not verify the implementation
  of a separately built library.
- Implementations must test successful cleanup, transfer, early exits and
  rejected misuse as applicable. Check the generated code and handwritten C++
  reference with Koichiro before compilation. Exercise valid paths with memory
  instrumentation. Record the checker version, scope and any trusted boundaries.

## Legacy Go-to-Nim targets

The KoutenDB-style policy below applies to the retained Go-to-Nim targets only.
Go-to-Nim's hosted backend emits Nim that uses ARC. `--mm:arc` is part of every
hosted managed target contract, and hosted differential-test paths must
preserve it. The F1 Nim freestanding backend instead uses `--mm:none`; F2b's
direct-C backend links no memory manager at all. Both accept only their audited
fixed-width value ranges, have no managed references, and cannot silently reuse
the ARC path.

ORC is explicitly unsupported. In Nim 2.2, ORC records possible cycle roots,
starts collection when an adaptive threshold is crossed, traverses the
candidate graph, and changes the next threshold according to earlier collection
effectiveness. The collection point, amount of work, destruction time, and peak
retained memory therefore depend on runtime history. Those properties are
incompatible with this project's strict embedded and hard-real-time contract.

ARC removes that deferred cycle-collection phase and makes the final strong
release the destruction point. The compiler rejects strong cycles so ARC does
not silently trade determinism for leaked cyclic graphs. This KoutenDB-style
model—ARC, acyclic strong ownership, generation-checked weak IDs, and explicit
foreign-resource release—is the complete managed-memory policy. The
freestanding lowest layer instead permits only explicitly bounded static,
stack, raw-region, or arena storage and must contain no managed reference. F1
currently emits stack/value-only logic and artifact-local fixed-size copy/fill
support. F2b emits a still narrower bool and signed/unsigned scalar expression,
local, and conditional core directly from typed IR to C and requires no
copy/fill support. Raw regions and arenas
remain later phases. The
architecture is defined in [low-level-backend.md](low-level-backend.md).

## Pomeranian types with internal cleanup

The KIR-to-C++ path supports values, read-only and mutable borrows and
consuming arguments. Serialized KIR records those decisions. The backend uses
references, moves and RAII destructors for these types. Concrete `owned:T`
storage is private and move-only, requires explicit hosted build metadata,
and supports transfer and replacement. Ordinary scalars remain values.

The new source frontend also has an initial hosted owning-string profile.
Strings lower to C++ `std::string` values with automatic copying and RAII
release, never user-managed free operations or exposed borrowed views. KIR
requires explicit hosted memory metadata for them, including strings nested
inside arrays, records and callback signatures. String-bearing aggregates retain
independent value-copy semantics and destroy their contained strings through
RAII. Fixed shape limits count value slots, not the allocated string payload.
Unused functions and null callback values do not bypass that policy. String
arguments/results keep value semantics; capture-free callback storage remains
a function pointer. This storage profile does
not complete the common allocator/budget integration or provide freestanding
strings; those remain separate work. See [hosted strings](cpp-strings.md) for
semantics, allocation costs and current restrictions.

Hosted `Array<T>` storage follows the same independently owned value policy for
the supported scalar, byte-string and [native enum](cpp-enum-containers.md)
elements, including supported recursively copyable payloads. Native enum leaves
also compose with owning Map values without introducing owner handles or
reference counters. C++ `std::vector` copies and RAII
release provide automatic lifetime management without user release calls or
shared reference counting. Length and eligible reads/searches borrow temporary
inputs; effectful later operands require an independent input snapshot.
Reversal, clipped slices and checked writes produce independent owning results,
never escaping iterators, references or boolean-element proxies. These copies
may allocate and are not a bounded-allocation or recoverable-exhaustion promise.
Concrete dynamic-array iteration owns one independent snapshot per loop.
Changing the original array or a mutable index/element binding cannot invalidate
that traversal. Checked reads borrow the snapshot when eligible, then copy out
the element value. Concatenation also snapshots its operands in source order
and returns independent storage; neither operation introduces shared backing
aliases or user-managed cleanup. Generic value loops require a `comparable` or
integer constraint, checked recursively through their supported storage shapes.
Owning strings are copyable values under this policy; their buffers still use
automatic RAII cleanup. Unconstrained parameters and move-only/shared/task/ref
backedges retain their existing ownership rejection. There is no general
ownership fixed-point analysis or manual cleanup escape through a constraint.
Public vector ABI transport and freestanding containers remain rejected until
their respective contracts are implemented. See
[dynamic collections](cpp-dynamic-collections.md) for the exact operations and
verification scope.

The C++ emitter can move a local Map or Array into a returned record or fixed
array when the builder reads it once and has no effectful operands. Adjacent
final projections from a new record can transfer separate owning fields into
their destination locals. The compiler keeps copies for repeated field reads,
later observations and borrowed parameters. This preserves independent source
values, including the collection fields of `Map.take` results.
See [collection storage verification](verification/collection-storage-moves.md).

[Native enum ordering](cpp-enum-ordering.md) reuses these automatic value copies
and existing sorting scratch storage. Ordered generic functions retain concrete
enum values and add no runtime type box, reference count or allocator. Cached
enum keys and nested result payloads are destroyed by ordinary RAII; their
acceptance does not establish bounded allocation or constant-time copying.

[Native enum Map keys](cpp-enum-map-keys.md) keep enum-typed keys in ordinary
owning tables. Stateless hash/equality functors use the underlying integer and
bypass enum-specific standard-library hooks, without new per-key allocations
or lifetime handles. Table nodes and nested values retain existing automatic
RAII cleanup; imported STL container transport and bounded storage are separate
contracts.

Hosted `mapKeys` and `mapValues` borrow a Map operand for one extraction and
copy its keys or values into an independently owned vector. The result never
contains native iterators, map element references or boolean proxies. Input
temporaries stay alive through the extraction; output strings and arrays clean
up by RAII. Editing/deleting the original Map or updating a returned array does
not invalidate the other value. Existing snapshot array iteration can therefore
traverse keys while replacing/deleting entries in the original table. Each
extraction and subsequent array-range snapshot may allocate/copy; no aliasing,
bounded allocation or universal copy-elimination guarantee is implied. Ordering
is unspecified and independent arrays do not form a paired entries contract.
Hosted `mapFromArrays` builds one owned table from checked equal-length arrays;
length mismatch returns an empty table without partial entries. Inputs remain
independent of the result. The key array is borrowed only when later operands
are structurally read-only; otherwise its pre-effect snapshot is retained.
`mapMerge` copies the left table once and borrows the right table during one
insertion pass. Eligible same-binding assignment reuses left storage only when
the right operand cannot observe its old value or invoke unknown code. Self-merge
retains the original snapshot. Neither operation exports iterators/references,
requires manual release, or provides bounded/recoverable allocation. Hash-table
bulk cost is expected linear, not a hard real-time bound.

Discarded Map operation results retain effects and automatic cleanup but do not
replace the caller's table unless explicitly assigned.

Dynamic-array conditional results evaluate their condition once and only the
selected branch. Lvalue branches produce an independent vector/string copy;
temporary results may move into the result. No mutable alias or unselected
branch allocation is introduced. Conditional trees containing resource-owner
operations remain rejected until ownership joins are modeled. Default sorting
borrows a read-only input when possible and sorts a new owning copy; it does
not mutate input storage or allocate the callback sorting index/key buffers.
Both selected/discarded values retain automatic RAII cleanup and the ordinary
hosted allocation-failure policy.

Checked `arrayPop`, `arrayShift` and `arrayRemoveAt` return a copied element and
an independently owned remainder, leaving their input unchanged. Input and
index finish once in source order; a pre-index snapshot is moved into the
remainder when needed, otherwise a read-only receiver is copied. The element
is copied before erasure, and empty/out-of-range cases return an ordinary
failure record without touching invalid storage. Both fields, including unused
string buffers and failed-result copies, are released by RAII. These O(n)
copy-producing APIs do not imply constant-time mutation, general buffer reuse,
manual release or bounded allocation.

Dynamic-array callback algorithms own an input snapshot before evaluating the
callback environment and any eager reduce seed or value-search fallback.
Mapped/filtered output, found values and captures are
independent values, with automatic RAII cleanup on return and ordinary exits.
Boolean elements are materialized before callback invocation, never exported
as vector proxies. Callback references must be structurally non-null (or have
a proven coalescing fallback); an unproven/null callback is diagnosed before
native execution, including for empty dynamic inputs. Resource/reference
captures and accumulator backedges retain their existing type restrictions.
This is not a general lifetime/ownership join or an allocation-free contract;
aggregate accumulators and by-value callback arguments can copy on each step.
Filtering grows output storage only for matches, while the input snapshot is
still an independent copy. Checked search exposes copied `{ok,value}` results;
it never exports a reference into snapshot storage. Eager fallback values are
also cleaned up automatically when a match makes them unnecessary.
Dynamic comparator/key sorting similarly owns its snapshot, two index buffers
and output, plus cached key values for key sorting. Keys are extracted once per
input element and ties preserve original order. No vector proxy, iterator or
reference to snapshot/key storage escapes. The merge machinery progresses even
for contradictory comparisons; callback-body cost, string copying and allocator
failure are not thereby bounded or made recoverable. All intermediate buffers
and discarded outputs are released by RAII, not user cleanup calls.
Dynamic `flatMap` owns one returned fixed/dynamic chunk per input iteration,
appends its scalar/string contents, and destroys the chunk before the next
callback. The result grows only for appended values; input and immutable
captures remain independent snapshots. Empty chunks still run their callbacks,
and discarded chunk/output strings are cleaned up automatically. No nested
dynamic storage, escaping iterator or manual release is introduced. Callback
cost, output length, string copying and allocation exhaustion remain unbounded
under the hosted value policy.

Void calls preserve inferred borrow/consume effects. Bare returns and function
fallthrough both trigger C++ RAII cleanup, including an owner moved into a void
callee. `TestVoidOwnedDifferentialAndNativeSafety` compares 788 inputs across
nine payload types with handwritten Go, checks exactly three allocations per
case, at most one live owner and zero live afterward, and runs independent
Valgrind/ASan/UBSan/LSan gates. These allocation counts describe this workload,
not a global resource bound; Go GC timing is not asserted to match C++ cleanup.
Generic resource tests also exercise the ownership contract. Fixed-arena-backed
managed C++ aggregates for strict freestanding targets remain pending and may
not silently allocate from a general heap.

Scalar switch dispatch uses a subject snapshot and case index, and integer
range uses a bound snapshot and independent counter. Both use native scalar
locals, not allocated control-flow objects. Switch case bodies/expressions
reject ownership-bearing operations until break/fallthrough joins have their
own ownership analysis; scalar-loop backedge restrictions remain in force.
The K3i source and foreign-switch safety matrices are recorded in
`verification-results.md`. Their clean tool runs are workload evidence, not
a proof of every future aggregate/owner composition or a WCET guarantee.

Fixed-length arrays with scalar leaves are native values: `[N]T` in Go and `std::array<T,N>`
in C++. They do not use the managed-owner allocator or reference counts and
require no manual release. Copies, by-value parameters/results and range
snapshots preserve independent values; checked indexing prevents native
out-of-bounds access. No array reference escapes a temporary. These statements
describe generated storage, not a claim that every host compiler keeps all Go
arrays on the stack. Array size, copy cost, stack use and WCET remain target
constraints. Recursive arrays, structural value records and capture-free
function elements preserve the same value semantics. Owned/reference leaves
and array C ABI layouts are not connected.

Capture-free callbacks stored in props or arrays are ordinary nonthrowing C++
function pointers, not reference-counted callable boxes. Copying their container
copies the selected callback without sharing a mutable slot or allocating an
environment. KIR callback-bearing declarations support recursive nil initialization;
function-bearing aggregate equality is rejected on both targets. A callback
copied out of a returned temporary never borrows that container. Escaping
captured environments remain unsupported pending explicit ownership/escape analysis.
Body-local hosted owners still release automatically on normal scope exit.
See [callback storage](callback-storage.md), [optional callbacks](optional-callbacks.md)
and their native safety results. Nullable slots use the same function-pointer
representation, with no additional memory manager.

Checked source generic functions specialize to concrete KIR value functions.
They introduce no runtime type dictionary, erased value box or ownership
manager: arrays/records retain value semantics and callbacks retain native
function pointers. Specialization may increase code size and build time;
compiler expansion guards are not target memory or execution-time budgets.
Source-owned generic resources and captured environments remain unconnected.
See [generic functions](generic-functions.md) for the accepted scope.

Multi-level reads retain intermediate subarrays by reference only within the
generated expression, avoiding row copies without exposing a borrowed value
to the user. Multi-level writes address the original array after evaluating
all indices and the RHS. Value parameters/results, explicit copies and range
snapshots still copy as required by source semantics. Trusted foreign C++
`std::array` value calls use exact `noexcept` signatures; these contracts do
not establish the safety of external function bodies or permit references to
escape. Neither path adds a manual allocation/release operation.
[Native owning string arrays](cpp-native-string-arrays.md) retain independent
byte ownership across value and reference boundaries. Reference results copy
through const storage even for native rvalues, preserving still-live native
strings. By-value calls move only the wrapper's existing snapshot into the
callee, avoiding an additional deep copy without consuming the source value.
Array shape limits do not bound string allocation or copy latency.
The K3j source and stateful native matrices in `verification-results.md` record
actual safety results; they are not an allocation-count or performance benchmark.

Indexed integer updates also use native scalar temporaries and one checked
element reference, without copying the array or allocating an update object.
The reference stays inside the update's lexical scope. Index and RHS execute
once before element access; runtime arithmetic uses the same Go-compatible
helpers as ordinary integer expressions. K3k records all eight widths, thirteen
source operators, observable foreign-call order and pre-trap effects. Strict
stack/work bounds and general owner-bearing array elements remain separate work.

A particular bare-metal product may additionally impose platform limits on
ownership depth, destructor work, allocation sizes, and allocator latency for
its whole-system worst-case execution-time proof. Verify those deployment bounds separately from ownership. The planned build-time
configuration and implementation phases are defined in
[embedded-target-profile.md](embedded-target-profile.md).

## Ownership rules

- Every managed strong edge is explicit and strong ownership cycles are
  rejected before Nim emission.
- Non-owning graph edges use an arena, slot, and generation `WeakID`. Stale IDs
  fail resolution and are never dereferenced.
- Byte slices and bounded maps with scalar or fixed-array keys use ARC-managed
  descriptors. Assignment and borrowing preserve Go aliasing; the ownership
  policy named `copy` creates independent storage, while `transfer` consumes
  the generated owner. Go's byte-slice built-in `copy` is separate: it writes
  into the caller-provided destination and handles slice overlap by direction
  switching without temporary allocation. A string source is read as immutable
  raw bytes and uses the same caller-provided destination.
- Byte-element `append` reuses the ARC backing when capacity permits. Growth
  allocates a replacement backing, copies only the visible prefix, and leaves
  existing aliases on the original backing. Strict profiles bound both paths
  with `maxSliceBytes` and the fixed-arena object limit. Slice-spread append
  direction-switches like `memmove` when source and destination overlap.
  String-spread append reads immutable raw bytes directly, including invalid
  UTF-8, and follows the same bounded capacity/growth contract without a
  temporary decoded buffer.
- Two- and three-index byte slicing allocate no backing storage. They retain
  the ARC backing and derive a new descriptor; the third index restricts the
  resulting capacity, so a later append grows under the normal bounded append
  contract when that restricted capacity is exhausted.
- Each byte-slice composite literal allocates one ARC backing directly, without
  an intermediate Nim sequence. Empty literals therefore remain non-nil, and
  keyed/implicit values are written in Go source evaluation order. Strict
  profiles reject the statically known literal length before allocation when
  it exceeds `maxSliceBytes`.
- Foreign resources use explicit close/release operations. Destruction is a
  final fallback and must not double-release an already closed resource.
- Raw managed references are not exported through the C ABI. Stateful objects
  cross the boundary as generation-checked opaque integer handles.
- Strict target profiles use fixed WeakID/export-handle slot arrays and may
  freeze compiler-owned allocation after translated Go initialization. Strict
  native ARC allocations use a profile-sized fixed byte arena with global live
  object and byte high-water counters. Static metadata remains outside that
  arena but is included in the linked ELF writable-load measurement and
  `maxStaticBytes` gate. Known compiled call paths are checked against
  `maxStackBytes`; unresolved runtime, interrupt, and device-startup stack
  contracts remain explicit integration requirements.
- KIR-to-C++ rejects consuming a borrowed value, use after consume,
  mutable-borrow temporaries, and conflicting mutable/consuming aliases.
  Branch joins conservatively retain a possible consumed state from continuing
  paths, while excluding paths that have returned. Branch-local return destroys
  other live C++ owners automatically and transfers a returned owner by value.
  Lexical KIR blocks destroy their local owners at block exit; outer ownership
  moves still affect subsequent code. A separate nine-payload, 788-input gate
  checks peak live allocations as well as zero remaining allocations, so cleanup
  delayed incorrectly until function exit cannot pass merely by avoiding leaks.
  Destruction is
  automatic through RAII rather than a user-authored memory operation.

## Move-only Box arrays

`arrayBoxTransfer` and `arrayBoxTransferAll` transfer element owners between
mutably borrowed matching arrays; the caller retains both array bindings.
`arrayBoxExchange` swaps owners without creating or destroying a Box. Checked
reserve/capacity operations allow the target buffer to be prepared first.
Receiver-alias handling is local to the guarded intrinsics and preserves the
existing read-only, observation and ordinary function-call checks. See
[transfer verification](verification/owned-array-transfer.md).

In-place `arrayBoxPush`/`arrayBoxInsert` retain the array binding and consume
the incoming owner even on failure; invalid insertion destroys that incoming
Box automatically. `arrayBoxTransferRange` moves a checked interval without
cloning payloads or consuming either array. Prepared buffers allow these
operations without further storage allocation; zero-length valid range
transfers do not grow buffers. See the [API contracts](cpp-owned-arrays.md#in-place-growth-and-range-transfer).

`arrayBoxTransform`, `arrayBoxRetain` and `arrayBoxCountIf` traverse copied
payloads through synchronous nonthrowing callbacks. Transform keeps every Box;
retain compacts owners in the original vector and releases only removed Boxes;
count borrows read-only. Callbacks cannot capture owners/references or expose
element aliases. Scalar captures and the collection operations allocate no
storage. See the [callback contracts](cpp-owned-arrays.md#synchronous-payload-callbacks).

`Box<string>` owns both its Box allocation and the string's character storage.
Moves preserve those allocations; reads and `Ref<string>` observations return
independent strings. Lexical observations prevent mutation/transfer until their
scope ends. Private payload temporaries are moved into construction, writes and
callbacks to avoid redundant buffer copies. `Array<Box<string>>` uses the same
automatic owner-array policy, while bounded/shared/weak profiles retain their
existing numeric/boolean payload restrictions. See [owned string contracts](cpp-string-owners.md).

Owner-array `sameValues`, `startsWith` and `endsWith` borrow both inputs and
compare payload storage without copying owners or heap-owning strings. Private
boolean observers never return a payload reference, so the language adds no
user-visible lifetime or manual-management obligation. The same observation
removes per-candidate string copies from value searches; needle preparation and
value-returning reads keep normal copy costs. Empty/self comparisons retain
value semantics, including NaN inequality. See the [comparison contracts](cpp-owned-arrays.md#borrowed-payload-comparisons).

Owner-array equality searches (`indexOf`, `lastIndexOf`, `includes`) compare
payload values under read-only borrowing. Relative `at` and absolute `read`
return independent checked payload copies; signed-minimum and unsigned-maximum
positions produce ordinary absent results. No stored Box or element reference
escapes. Input/needle/position stages retain lifetime and alias checks, with no
additional integer algorithm allocation. See the [contracts](cpp-owned-arrays.md#payload-equality-searches-and-relative-access).

Read-only owner-array value searches (`find`, `findLast`, `findOr`, `findLastOr`
and their explicit `arrayBox...` forms) return independent payload copies. They
retain the vector and every Box, pass value snapshots to predicates, and never
return an element owner or borrowed element reference. Fallback values are eager,
prepared after callback captures and before the scan, including empty/hit cases.
Integer searches need no algorithm allocation; owning strings and user callbacks
retain their ordinary costs. See the [search contracts](cpp-owned-arrays.md#read-only-value-searches).

Standard `map`, `flatMap`, `reduce`, `reduceRight`, `findIndex`, `findLastIndex`,
`some`, `every`, `countIf` and `forEach` select read-only payload operations when
their input is an owner array. They share the explicit `arrayBox` contracts;
normal value arrays keep their existing semantics. `forEach`/`arrayBoxForEach`
pass independent values to void visitors and allocate no algorithm storage.
Void results cannot be used as values. Input factories and callback receivers
are evaluated once in source order. See [standard algorithm contracts](cpp-owned-arrays.md#standard-algorithm-names).

`arrayBoxMap`/`arrayBoxFlatMap` read-only borrow owner arrays and return
independent copyable value arrays. They clone no Box and expose no owner
reference. Map reserves its result once; fixed nonempty flatMap chunks reserve
with checked multiplication and move their private elements into the result.
Dynamic chunks retain one-pass evaluation and ordinary vector growth. Output
mutation and source-owner destruction are independent. Payload/capture copies,
output storage and callbacks retain their normal costs. See
[value-mapping contracts](cpp-owned-arrays.md#independent-value-mapping).

`arrayBoxReduce`/`arrayBoxReduceRight` read-only borrow existing owners and
fold independent payload values into a copyable accumulator. The seed is
materialized after callback/capture preparation, including for empty input.
Each private accumulator and payload is moved into the callback frame; the
original array and variable seed retain their values. No owner reference
escapes, and no algorithm buffer is allocated. Strings, nested containers and
callback bodies retain their normal costs. See [seeded fold contracts](cpp-owned-arrays.md#seeded-owner-folds).

`arrayBoxFindIndex`, `arrayBoxFindLastIndex`, `arrayBoxSome` and `arrayBoxEvery`
read-only borrow existing owners and stop when their result is known. They
neither move nor mutate owners, and use no algorithm allocation. Predicates
observe independent payloads, so no element reference escapes; string/capture
copies and callback bodies retain their normal costs. See
[short-circuit query contracts](cpp-owned-arrays.md#short-circuit-owner-queries).

`arrayBoxSort`/`arrayBoxSortBy` sort indices before permuting existing owner
handles in place. They preserve Box and payload identities and array capacity,
using temporary index/key buffers with automatic scope cleanup. Independent
value snapshots protect callback boundaries; no owner reference escapes.
Key extraction runs once per original element. See [owner sorting](cpp-owned-arrays.md#stable-owner-sorting).

`arrayBoxSwap` and `arrayBoxMove` rearrange existing owners through an inferred
mutable borrow; neither allocates nor releases a Box. `arrayBoxTruncate` and
`arrayBoxClear` destroy only the removed owners and retain vector capacity.
Bounds are checked before mutation, including signed minimum and unsigned
maximum indices. Prefix truncation validates a length directly, without
subtracting from a possibly minimum signed integer. See
[rearrangement verification](verification/owned-array-layout.md).

`arrayBoxPop`, `arrayBoxShift` and `arrayBoxRemove` destructively extract an
independent scalar from a mutably borrowed owning array. Successful extraction
automatically destroys exactly one Box; empty or out-of-range extraction changes
nothing. The vector retains capacity, with no new allocation during extraction.
The scalar result cannot outlive borrowed vector storage because it contains
no reference to that storage. See [extraction verification](verification/owned-array-extraction.md).

`fill`, `copyWithin` and `reverse` mutably borrow owner-array storage, with
left-to-right operand preparation and safe clipped signed ranges. Fill/copy keep
positional Box identities; reverse permutes owners. These operations preserve
capacity and length, with no integer-path allocation or reference counting.
String copying retains ordinary independent-value costs. The source checker
rejects readonly/moved storage and mutation of a retained receiver while
preparing operands. See [range contracts](cpp-owned-arrays.md#borrowed-range-mutations)
and [range verification](verification/owned-array-ranges.md).

`extract` moves a selected interval of existing Box owners into an independent
result vector, allocating only that vector buffer when nonempty. `erase`
automatically releases selected owners and payloads. `rotateAt` rearranges
existing handles with no allocation or destruction. Original capacity and
surviving owner identities are retained; no string payload is cloned during
partitioning or rotation. All use ordered mutable borrowing and automatic
scope cleanup. See [segment contracts](cpp-owned-arrays.md#owner-preserving-segment-operations)
and [segment verification](verification/owned-array-segments.md).

`splice` combines an inferred mutable receiver borrow with ordered incoming-Box
transfers and returns a checked record owning the removed Boxes. No Box or
string payload is cloned. A result buffer is allocated only for nonempty
removal; input storage grows once only when needed. Container-size rejection
preserves the input and releases prepared insertions automatically. Actual heap
exhaustion retains the hosted profile. Multiple insertions use linear handle
work through erase/append/rotate. See [splicing contracts](cpp-owned-arrays.md#checked-owner-splicing)
and [splice verification](verification/owned-array-splice.md).

`extractIf` stably transfers matching Boxes to an independent result, while
`removeIf` destroys matches. Both retain source capacity, scan original indices
once and compact surviving handles in place. Extraction lazily allocates one
result buffer on the first match, sized to the remaining-candidate upper bound;
a miss adds no result storage. Predicates receive independent payload snapshots,
so string/capture copies retain normal costs. No Box is cloned or reference
counter introduced. Ordered operand preparation and ordinary owner/view guards
remain active. See [predicate contracts](cpp-owned-arrays.md#predicate-directed-owner-transfer-and-removal)
and [predicate verification](verification/owned-array-predicates.md).

`Array<Box<T>>` is move-only storage for the supported concrete Box payloads.
It uses a native `std::vector` of the existing unique owners. Array construction,
append, concat, reversal and slicing transfer owners rather than copy them;
whole-array assignments and private function calls infer the same transfers.
Read-only observations borrow storage and copy out scalar values. Payload writes
and Box replacement infer mutable borrowing, including stable record fields.
No element reference escapes these operations, no reference counter is added,
and callers do not release elements manually.

The existing `Array<T>` value-copy policy still applies to copyable elements.
The move-only path is a separate storage/effect rule selected by the element
type. Its operations do not silently clone Box allocations. See
[owned arrays](cpp-owned-arrays.md) for checked access, evaluation order and
replacement-on-failure semantics.

## Minimal Unsafe and koichiro integration policy

Manual management does not waive verification. Check the implementation of
each supported allocation, borrow, transfer and release operation, including
the contracts at C and C++ boundaries. Keep the source and KIR checks for
ownership and aliasing. Reuse a checked library contract across calls.
High-level wrappers must check their internal resource handling and expose
any remaining obligations in their public API.

An `@unsafe` exclusion, a trusted declaration or an unexamined function body
is outside the verified scope. Record such boundaries explicitly. Keep positive
and negative gate controls, compare observable behavior with handwritten C++
(or C for C imports), and run the native memory checks below. Timing, device
protocols and resource budgets require independent evidence.

K5a's first native foreign-call implementation is an explicit trusted boundary:
hosted metadata, scalar values, declared pure/nothrow effects, `safety: "trusted"`
and a recorded reason. Native compilation checks the header signature and
`noexcept`, not body safety or purity. `trustedCPPCount` reports imported
declarations, not verified functions. Verification of the imported body requires separate evidence.

K5b additionally accepts explicitly stateful scalar imports. Compile-time effect
propagation and native scalar temporaries preserve call order; they add no
heap-backed argument frame or runtime ownership analysis. Argument trees with
owners or generic types are rejected when sibling sequencing is needed, rather
than copying owners or silently changing their lifetime. Pure sibling expressions
retain their existing ownership behavior. This is not foreign-owner support or
a relaxation of the hosted/trusted boundary, and it introduces no user-managed
memory operations. Reading mutable external state must be marked stateful too.

## Required verification matrix

The workload-level C++ results, allocation counts, successful instruments, and
explicit LSan limitations are indexed in
[verification-results.md](verification-results.md#c-memory-safety-evidence-index).

Ownership-sensitive changes are not complete after functional tests alone.
The generated hosted ARC artifact, freestanding object, and lower-level ownership runtime are checked
with the following independent tools:

| Tool | Required signal |
| --- | --- |
| AddressSanitizer (ASan) | No out-of-bounds access, use-after-free, double-free, or other address error. Leak detection is disabled in this run so the signal remains independent from LSan. |
| LeakSanitizer (LSan) | Standalone leak instrumentation reports no reachable ownership path as leaked. |
| UndefinedBehaviorSanitizer (UBSan) | Execution stops on the first enabled C-level undefined behavior, with stack traces enabled. |
| Valgrind Memcheck | No memory error and no definite leak in the unsanitized ARC artifact. |

The test suite treats an available tool reporting an error as a failure. A tool
may be skipped only when its compiler/runtime is unavailable or the execution
environment prevents that sanitizer from operating; the published result must
identify the skip rather than presenting it as a pass.

Hosted task, channel and shared atomic fixtures also run ThreadSanitizer
after an independent race-detection control. Reports identify execution
environments that cannot run the control. See
[shared atomic verification](verification/atomic-operations.md#hosted-shared-atomic-storage).

## Performance boundary of automatic management

An `Atomic<T>` handle shares one native atomic object. Construction allocates
one state on the verified hosted toolchain. Copying the handle preserves the
object's lifetime, and operations on an existing binding use that state
directly without making another handle copy. The final copy releases the
state automatically. [Shared atomic storage](cpp-atomics.md#shared-atomic-storage)
documents blocking and target limits.

The `std/text` module returns ordinary owning strings, cut-result records and
`Array<string>` values, not views or shared backing storage. Its trim operations
scan byte boundaries and copy the retained range once. Split operations search
the original input with a cursor, copy each retained field and reuse the existing
local-vector append/move lowering instead of explicitly rebuilding the result
array on each append. By-value parameters and results still incur normal hosted
allocation/copy costs; the module adds no runtime memory manager, manual release
operation or bounded/freestanding guarantee. Empty and extreme split limits are
normal handled inputs, not allocation-exhaustion or intentional-crash tests.

Whole-string `text = text + suffix`/`text += suffix` assignments can use native
`std::string::append` when the suffix is independently read-only, contains no
destination reads and the destination is a local or value parameter. The
compiler never assumes an arbitrary call is pure. Self/slice reads, calls,
unknown operations, borrowed/consuming parameters and nonmatching expression
shapes keep the ordinary snapshot path. This optimization does not mutate KIR
or move caller storage. Standard text join and ASCII case builders use that
same general lowering; it adds no reference counter or memory-management API.
Output growth, input/iteration snapshots and by-value calls still allocate/copy
normally, with the existing hosted allocation-failure policy. No allocation-
free, bounded-resource, throughput or worst-case timing guarantee is implied.

Scope-exit `defer` retains independent supported value snapshots, including
strings, complex scalars, fixed/dynamic arrays, recursive Maps, copyable
records/value classes and nullable capture-free function values. Recursive
frontend and KIR checks forbid hidden owners, references and capabilities,
including in callable signatures; this does not defer borrowing or ownership transfer. Registration
evaluates explicit arguments once in source order. Each staged snapshot moves
into inline guard storage to avoid an extra closure-capture copy, and guard
destruction invokes cleanup before automatically releasing retained values.
String/vector/Map copies and ordinary by-value cleanup parameters can still
allocate; neither heap-free execution nor a worst-case duration is asserted.
Scalar-only guards retain the existing allocation-free storage profile.

Generic deferred calls first validate the ordinary generic signature and
constraints, then substitute actual type arguments into the callee's capture
types and apply the same snapshot checks. Read-borrowed generic parameters
observe the guard's owned copy only while cleanup is executing; source borrows
are not retained across lexical scopes. Consuming/mutable-borrow parameter
modes and type-dependent captures without a universal copy bound remain rejected.
Bounded generic callers use the same recursive snapshot proof; complex scalars
and value classes retain their ordinary value layout. Type arguments
are compile-time C++ template selections, not runtime ownership metadata.

C++-class execution efficiency is a required design property: use equivalent
handwritten C++ with comparable algorithms and memory layout as the reference,
not merely the fact that the generated artifact is C++. The architectural
acceptance criteria are in [kir.md](kir.md#execution-efficiency-design-requirement).
This requirement does not assert measured parity or permit weakening safety.

KIR ownership inference and use/borrow validation run in the compiler. The
generated program does not run that analysis dynamically. The fixed-point
inference currently rescans function bodies while propagating consumes; large
call graphs can therefore increase compilation time and need separate scaling
measurements.

Runtime costs still exist: actual allocation/deallocation, payload access,
pointer indirection, owner validity checks, and destruction. The current hosted
`owned:T` wrapper requests a heap allocation on construction, checks its
pointer when read, and uses private `std::unique_ptr<T>` storage. It has no
reference counter or cycle collector. Ordinary scalar values remain unboxed.
This first concrete owner is not a recommendation to allocate every integer on
the heap, nor evidence that heap ownership is as cheap as a stack value.

Simultaneous scalar assignment uses typed native locals to preserve RHS-before-
write semantics; it introduces no heap-backed assignment frame or reference
count. Scalar `discard` still checks nested ownership effects at compile time
and evaluates the generated expression, rather than dropping calls or traps.
Raw-owner discard is not yet supported. The assignment differential workload
has separate tool evidence in [verification-results.md](verification-results.md);
it is not an allocation/throughput benchmark or a proof of bounded stack use.

Statement-only conditional calls (`flag ? callA() : callB()`, `flag && call()`
and `flag || call()`) normalize to ordinary checked conditionals before effect
analysis. Only reached calls run; their discarded string, array and extraction
record results use ordinary RAII cleanup. No closure allocation, reference
counter or runtime ownership analysis is added by this syntax. Both branches
remain subject to existing consume joins and borrow/capture validation; syntax
sugar cannot make a conditionally consumed owner available afterward. Caught
source errors and deferred calls retain the same scope cleanup as explicit
`if` statements. This is not a new general raw-owner discard facility.

Dynamic `toSpliced` stages its array, start, delete count and inserted values in
source order. The prefix and retained suffix are copied into one independent
output vector, while staged inserted strings/values move into that output.
Read-only operands allow borrowing the input for the operation; otherwise the
ordinary snapshot rule protects it before later operand effects. No mutable
view escapes. Discarded results use RAII, and existing consume/borrow joins
remain enforced. Size arithmetic is checked before reserving output capacity;
this is not bounded or recoverable allocation and does not promise elimination
of every operand snapshot or per-string allocation.

Hosted dynamic arrays can own concrete structural records/fixed arrays whose
recursive leaves are ordinary scalar/string values. Copying duplicates the
complete payload, not pointers to fields. Checked misses recursively default
their value. Nested dynamic containers, owners, references, callables and
non-concrete/nominal aggregate payloads remain outside this profile. Extending
the allowed value shape does not introduce reference counting, user release or
an unchecked lifetime escape. Record dependency/prelude discovery traverses
dynamic payloads so C++ definitions exist before their vector uses.

`mapEntries` copies keys and values into paired record elements;
`mapFromEntries` borrows its unary input for the construction pass and copies
each pair into an independent output table. Duplicate keys replace the earlier
value in array order. Input/output changes cannot affect stored snapshots.
All temporaries use native RAII, including discarded arrays and Map results.
Snapshot work is linear plus payload copies; hash insertion has expected linear
bulk cost, not a worst-case bound. Output reserves capacity once, but strings
can allocate individually. This is not bounded allocation, allocation-failure
recovery, native iterator transport or a new public container ABI.

Source `new Map<K,V>(entries)` reuses the same construction operation with
explicitly checked declared types. Direct Map `for-of` first materializes the
independent entry snapshot, then uses ordinary checked dynamic-array reads.
No reference into the input table survives into the body; mutation of that table
therefore cannot invalidate traversal. Each item binding owns its value and
cleans up on ordinary scope exit, continue, break or return. Iterator storage
cleans up with the enclosing snapshot scope. This costs O(n) copied entries
before traversal plus payload-copy cost; it is not a zero-copy/native-iterator
facility. Existing owner/reference backedge restrictions remain in effect.

Generic rest calls build the same independently owned arrays as concrete rest
calls. Type inference and private checked-expression markers are compile-time
operations only: they add no runtime type dictionary, closure box or reference
counter. Argument expressions remain in source order and execute once, even
when a spread provides the element type for preceding empty literal spreads.
Forwarding and recursion retain ordinary array value-copy/RAII semantics;
changing a callee's rest array cannot mutate its caller's storage. Aggregate
specializations must satisfy the existing copyable dynamic-array element rules.
Allocation and payload copying can still occur on each call. This is not a
zero-copy, recoverable-OOM, bounded-allocator, stack-bound or WCET guarantee,
and no explicit application release/free is introduced.

Concrete rest functions may also have defaulted fixed parameters. Private
ordinary-call adapters evaluate missing defaults in declaration order and then
supply an empty rest array. Supplied arguments are evaluated before those
defaults; supplied fixed values never execute their skipped initializers.
Default-created strings, arrays and local owners retain ordinary value/RAII
cleanup. Passing an existing owner still follows the callee's inferred
borrow/consume contract, and the adapter is not an escape or alias override.
Public scalar wrappers expose neither the private adapters nor a native
optional/variadic ABI. Bounded rest allocation remains unconnected; default
construction and copying are not allocation-free claims.

Generic default adapters retain all type parameters and their constraints and
forward them explicitly to the original function. This is compile-time type
information, not a runtime dictionary or new reference-counted environment.
Initializers are checked universally, including unused omitted-argument paths;
unsupported owner/reference specializations cannot be hidden behind a default
adapter. Concrete array/record/string values keep ordinary independent copies
and automatic cleanup. The checked freestanding profile still rejects unresolved
generics, including scalar-only adapters: lack of an inherent allocation does
not establish the configured stack, work or native-runtime bounds.

For container, sharing and allocator changes, preserve observable semantics
and follow the [API cost review](api-performance.md). Compare unsanitized
release builds with handwritten C++ using matching workloads and allocation
policies. Use C as the baseline for operations implemented by C imports.
Report throughput, allocation counts and bytes, peak live memory and latency
distributions separately from compiler time. The [Box measurement](verification/api-cost.md)
tests a local owner whose payload never escapes. Stack placement, allocation elimination, and bounded pools
are possible later optimizations, not completed features. Deterministic scope
cleanup alone does not prove bounded allocator or destructor latency.

Valgrind and sanitizer instrumentation are verification configurations, not
normal release output. Their execution overhead affects test time; tests also
pay for compilation and multiple independent executable runs. Keep focused
checks for affected changes and retain full/native-safety gates for integration
and ownership-sensitive changes. Report skips honestly rather than making
verification faster by silently removing required checks.

The K2e integer-update matrix illustrates why these checks stay separate:
normal result comparisons passed while UBSan found signed overflow caused by
C++ promotion of 16-bit unsigned multiplication operands. The shared helper now
keeps the working arithmetic unsigned before narrowing. This is a semantic/UB
fix, not a change to allocation policy or evidence of benchmarked speed.

## Differential requirement

The direct frontend's scalar `for` normalization uses the same while ownership
gate. Post operations execute once on ordinary iteration and on this loop's
continue edges, never on nested-loop continues or break/return edges. No
managed allocation or first-iteration flag is introduced. Inserting a scalar
post before continue is not a general destructor-order rule: move-only/shared/
task/reference iteration values and resource captures remain rejected pending
explicit backedge and cleanup analysis.
Native post code may appear at multiple continue sites; semantic and sanitizer
success is not a code-size or runtime-speed benchmark.

The initial KIR `while` implementation has an explicit scalar-only ownership
boundary. Neither its condition nor nested body may contain ownership-bearing
resources or unconstrained generic values, even as arguments hidden inside
scalar-returning calls. Integer/comparable constraints prove copyable generic
value shapes admissible without relaxing resource ownership checks.
Outer ownership state remains unchanged by the loop; prior moves must not be
forgotten merely because the loop body can return, break or continue. Scalar callees may manage
their independent local resources under the existing function-level policy.
This is not a loop ownership fixed-point analysis. Supporting per-iteration
owners, ownership carried between iterations, owned-resource break/continue cleanup and borrowed
aliases requires dedicated backedge invariants before relaxing this boundary.
That future analysis remains compiler-managed, not manual user memory management.
Neither this rule nor a test timeout proves iteration bounds, stack limits or WCET.
Unlabeled scalar jumps now use native Go/C++ control flow, with compile-time
scope/termination checks. This does not relax the ownership-bearing loop ban or
introduce user-managed destruction or lifetime annotations.

Every accepted mapping starts with equivalent handwritten Go. The Go program
and generated Nim program execute against the same independent oracle. Tests
compare observable values, errors, mutations, alias/copy behavior, and any
ordering that the supported Go subset promises. For operations such as map
iteration, where Go deliberately leaves order unspecified, the oracle must be
order-independent.

See [verification-results.md](verification-results.md) for the latest checked
matrix and [p1-ownership.md](p1-ownership.md) for the detailed lowering rules.

## Integer-constrained Map specialization

[Generic integer Map keys](cpp-integer-map-generics.md) instantiate ordinary
C++ tables with a concrete fixed-width integer key. Key constraints are checked
in every typed location, including unused signatures and type arguments;
aggregate value fields retain their recursive copy proof. Key/value inference
and substitution occur at compile time. No boxed key, runtime dispatch,
reference counter, allocator change or user-managed release is introduced.
Copies, checked absence, iteration snapshots and nested payload cleanup retain
the automatic ownership policy. These hosted tables do not imply bounded
allocation, recoverable allocation failure or a measured runtime speedup.

## Module generic arrow declarations

[Module-level generic arrows](cpp-module-arrows.md) reuse ordinary checked
function signatures, constraints and specialization. Module declarations do
not introduce a runtime callable allocation or change the automatic ownership
policy. Inner lexical arrows retain the existing synchronous immutable-capture
rules and recursive copy proofs. Generic array selection traverses an owning
input snapshot with const iterators; callback positions are scalar counters
rather than buffer indices, and boolean proxy values are materialized before
calls. Snapshots, captures and selected/fallback values retain RAII cleanup.

## Module rest arrow declarations

[Module rest arrows](cpp-rest-arrows.md) use the existing typed rest packing,
value-default adapters and recursive copy-value checks. Packs own their Array
storage; modifying a rest parameter or returned pack does not mutate caller
arrays. Saved source references retain declaration identity and resolved type
arguments at compilation. Scope-bound local rest lambdas use the checked capture profile below;
general escaping/mutable rest values remain rejected. A frontend declaration marker adds no generated runtime
field, callable allocation, reference counter, manual release operation or
allocator-policy change. Empty packs retain the hosted profile.

## Scope-bound local rest callables

[Local rest arrows](cpp-local-rest.md) reuse checked immutable capture
environments and independent owning packs. Immediate and inferred const-bound
calls retain lexical type arguments and recursive copy proofs. Hidden captures
precede visible arguments, and default selection subtracts that hidden prefix.
Aliases preserve resolved symbols across shadowing; nested callables retain
known targets and their environments. No heap closure object, runtime reference
counter, manual release operation or allocation-policy change is added. Value
snapshots retain ordinary copies and RAII cleanup. Mutable/resource captures,
escaping rest values and unproved symbolic arguments stay rejected.

## Fixed-array rest inference

[Typed fixed-array spreads](cpp-fixed-rest.md) provide exact element evidence
without weakening recursive copy checks. Typed zero-length arrays retain their
element contracts and hosted packing requirements. Checking saves producers
for once-only lowering; fixed/dynamic concatenation retains independent owning
values and existing RAII cleanup. No new allocator, runtime reference counter,
manual release API or KIR storage category is introduced.

## Owning string/byte conversion

[Runtime-sized byte conversion](cpp-dynamic-bytes.md) copies strings into owning
`Array<uint8>` storage and fixed/owning byte arrays into independent strings.
Each source is evaluated once and kept alive through a single reserved range
traversal. Empty conversions need no null-pointer access. Copies and temporary
results retain ordinary value semantics and RAII cleanup; no escaping view,
new allocator, reference counter or manual release operation is introduced.
The hosted policy remains required, including for empty inputs.

## Byte conversion methods and standard functions

[Byte conversion methods and std/text wrappers](cpp-byte-api.md) use the existing
independent string/byte-array conversions. Receivers execute once; empty,
chained and discarded results retain ordinary automatic cleanup. Standard
exports can be saved, captured and used as callbacks under existing value
checks, with no escaping byte view, new closure representation, allocator or
reference counter. Wrapper calls retain their existing copy costs. The hosted
policy and supported native public signatures remain unchanged.

## Partially explicit generic selection

[Partial type prefixes](cpp-partial-type-inference.md) resolve entirely during
checking. Direct calls, concrete function values and saved receivers still use
existing constraint, recursive copyability and lifetime checks. Inference adds
no runtime type dictionary or polymorphic value representation. Arrays, strings,
records and receiver snapshots retain independent value copies and RAII cleanup;
there is no new allocator, reference counter or manual release operation.

### Explicit copies of owner arrays

Owner-array `clone` and `cloneRange` create independent Boxes by explicitly
copying supported payload values. `toValues` creates ordinary independent value
snapshots. All three borrow their input read-only and retain its owner identities
and capacity. These operations do not add implicit copying to assignment or
ordinary calls. Empty copies avoid allocation; nonempty copies reserve one
result buffer, with one new owner per selected Box and ordinary string-copy
costs. Cleanup remains automatic. See [the API contract](cpp-owned-arrays.md#explicit-owner-copies-and-value-snapshots).

### Staging core owner-array mutation

Core owner-array methods and their equivalent builtins prepare the receiver and
operands in source order before mutating storage. Completed temporary factory
borrows end between stages, while a stable receiver remains protected throughout
preparation. Payload/index snapshots may read that receiver; nested mutations,
consuming it during preparation, or reading owners already transferred by an
earlier stage are rejected. Persistent storage views still prevent mutation.
Methods lower directly to existing KIR operations and add no runtime adapter.
See [the operation contracts](cpp-owned-arrays.md#basic-mutating-methods).

### Native enum owners and observations

Concrete scoped C++ enums retain nominal identity and fixed-width representation
inside unique `Box<E>` owners, lexical `Ref<E>` observations and owning Box
arrays. This uses the existing private unique storage and automatic cleanup;
ordinary enum values remain unboxed. Read/write/move operations introduce no
new ownership mechanism, and live observers still prevent mutation or transfer.
Enum payload copies are independent values. The native hosted profile and
header/comparison guards remain enforced through capability-wrapped signatures.
See [managed enum storage](cpp-native-enums.md#managed-enum-storage).

### Native enum sharing and bounded slots

Concrete scoped native enums participate in explicit immutable `SharedBox<E>` /
`WeakBox<E>` sharing and in the build-configured `BoundedBox<E>` slot pool.
Shared payloads expire with the final strong owner; weak handles can keep a
control block allocated until the final weak owner ends. Bounded payloads use
fixed byte storage and automatic slot release, without heap or reference-count
work. All supported bounded representations share one quota, including when a
released slot is reused for a different enum width. Native headers keep their
hosted-profile requirement. Neither path exposes a user-managed free/delete API.
See [enum lifetime verification](verification/enum-lifetimes.md).
