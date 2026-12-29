# Koichiro-required native imports

An annotated native import requires a fresh Koichiro memory-borrow check before
the driver can return KIR or C++:

```ts
// @koichiro
import cpp { First } from "numbers"

function result(): int64 {
  return First([1, 2, 3, 4])
}
```

This is the first `koichiro-borrow.v1` profile, not arbitrary C++ verification.
Ordinary unannotated `import cpp` remains an explicitly trusted catalog boundary.
An annotation on one import does not silently certify other imports.

## Native adapter and catalog

Put the adapter header next to its binding catalog. An initial adapter is an
unqualified inline C++ free function taking one read-only scalar pointer/count
pair, optionally accompanied by fixed-width integer or boolean value arguments,
and returning a fixed-width integer or boolean. For example:

```cpp
#pragma once
#include <cstdint>
#include <cstddef>

// @koichiro
// @borrows(input)
// @counted_by(input: count)
inline std::int64_t first_or_zero(const std::int64_t* input,
                                std::size_t count) noexcept {
  return count == 0 ? 0 : input[0];
}
```

Each implementation needs its own adoption and borrow annotations.
`@counted_by(input: count)` gives Koichiro the pointer's element count for
bounds analysis. The generated call passes the array's data and size.

```json
{
  "version": 1,
  "libraries": [{
    "name": "numbers",
    "functions": [{
      "name": "First",
      "parameters": [{"name": "values", "type": "array:4:i64"}],
      "result": "i64",
      "contract": {
        "header": "numbers.hpp",
        "symbol": "first_or_zero",
        "effects": "stateful",
        "noThrow": true,
        "safety": "trusted",
        "trustReason": "The borrow check does not establish numeric semantics or bounds.",
        "parameterPassing": ["const-buffer"],
        "noEscape": true,
        "borrowParameter": "input"
      }
    }]
  }]
}
```

`borrowParameter` names the native pointer parameter, not the frontend's local
wrapper parameter. Pointer/count types, return type and `noexcept` must match
exactly. Overload sets and implicit conversions are not accepted by this profile.
Zero-length source arrays are allowed when the adapter handles count zero.

### Declaring the bound in Pomeranian

Put a standalone `// @counted_by(pointer: count)` comment before an
`import cpp` to require a borrow and bounds check on the native adapter.
The names refer to the C++ declaration. The catalog determines which
expanded argument carries the array pointer and which carries its actual
element count.

```ts
// @counted_by(input: count)
import cpp { Sum } from "checked"

function result(): uint64 {
  return Sum([1, 2, 3, 4], 32)
}
```

Use the inline scalar adapter profile above with one `const-buffer`
parameter. The verifier matches the named native parameters to the
catalog's expanded argument positions after any permutation. It writes
the annotation at the native definition in the frozen C++ snapshot and
checks the snapshot with file-wide bounds enabled. Keep the adapter's
`@koichiro` and `@borrows(input)` comments for the verified borrow.

When an annotated import selects several bindings, each must have the
specified pair. All bindings that call the same native symbol in the
translation unit must agree on the pointer and count positions. For a
counted binding the evidence includes the count parameter and the
annotated snapshot's SHA-256.
See the [counted import verification](verification/kenbi-counted-import.md).

### Declaring an exclusive native pointer

Use `// @unique(input)` before a verified `import cpp` to declare an
exclusive native pointer in the same single-buffer profile. The name is the
C++ pointer parameter named by the catalog's `borrowParameter`. The adapter
retains its verified-borrow contract. Koichiro also checks whether the pointer
escapes and whether calls covered by the checker alias an exclusive argument.

```ts
// @unique(input)
// @counted_by(input: count)
import cpp { Sum } from "checked"
```

Both source comments can be used on the same import. Aliases of the same
native definition share one frozen copy with the combined contracts.
The selected checker must demonstrate both the alias and escape diagnostics
before the adapter is accepted. See the
[exclusive import verification](verification/kenbi-unique-import.md).

### Copying a returned pointer from the input buffer

Use `// @returns_into(input)` before an `import cpp` whose adapter returns
a nullable `const T*` into its read-only fixed integer buffer. `input`
names the native `borrowParameter`. Keep `@koichiro` and `@borrows(input)`
on the adapter, and use `@counted_by(input: count)` where the adapter
indexes the buffer using the native count.

```ts
// @returns_into(input)
// @counted_by(input: count)
import cpp { Select } from "checked"

function result(): uint64 {
  const selected = Select([11, 21, 30, 31], 3)
  return selected.present ? selected.value : 0
}
```

The catalog uses `resultPassing: "optional-value-const-pointer-copy"`
and `resultLifetime: "until-copy"` with the source result
`{ present: boolean, value: T }`. `T` is the same fixed-width integer
type as the buffer element. Every pointer-copy alias of the native symbol
in the module declares the contract.

Koichiro checks returned-pointer provenance in the frozen adapter and enables
reference analysis over the generated translation unit. The adapter returns
non-owning pointers. The leaf profile rejects explicit `new` and C allocation
primitives. The catalog contract still covers allocation hidden behind APIs
outside the modeled effects. The wrapper checks
that the address identifies an actual element of its live array snapshot,
then copies that element. Null, one-past and other nonmember addresses
produce `present: false` with a zero payload. The empty-array wrapper still
calls the adapter and returns an absent value. On the supported hosted
toolchain the membership check takes constant time. Only the copied value
crosses the source boundary.

See the [returned-pointer verification](verification/kenbi-returns-into.md).

### Declaring pointer nullability

`@nonnull(input)` applies to the native input named by `borrowParameter`.
This binding must pass a nonempty fixed array through `const-buffer`.
The compiler derives the non-null argument from that array and attaches
Koichiro's marker to the generated C++ pointer declaration. An empty-array
binding to the same C++ symbol can use its own contract.

`@nullable` applies to the pointer returned by an import with a checked
`@returns_into` contract. The generated C++ pointer carries the marker and
retains the null and array-membership checks. The result uses the same
`{ present: boolean, value: T }` type.

```ts
// @nonnull(input)
// @nullable
// @returns_into(input)
// @counted_by(input: count)
import cpp { Select } from "checked"
```

Each marker is an explicit Koichiro requirement. Before accepting the binding,
the compiler runs a static control for null-state tracking and keeps
ownership checking enabled for the generated unit. See the
[pointer-nullability verification](verification/kenbi-pointer-nullability.md).

### Scalar arguments and native argument order

Value arguments can precede or follow the array in source. Each parameter needs
an explicit `value` or `const-buffer` passing mode. The profile still requires
exactly one array borrow; adding scalar arguments does not permit a second
pointer, mutable reference, floating-point value or owning resource.

For example, a source binding with parameters `(values: [4]int64, scale: int64,
negative: boolean, bias: int64)` can call this native API:

```cpp
// @koichiro
// @borrows(input)
// @counted_by(input: count)
inline std::int64_t weighted(std::int64_t bias, const std::int64_t* input,
                             std::size_t count, std::int64_t scale,
                             bool negative) noexcept {
  std::uint64_t total = static_cast<std::uint64_t>(bias);
  for (std::size_t i = 0; i < count; ++i)
    total += static_cast<std::uint64_t>(input[i]) * static_cast<std::uint64_t>(scale);
  if (negative) total = std::uint64_t{0} - total;
  return std::bit_cast<std::int64_t>(total);
}
```

The adapter needs the allowed `cstddef`, `cstdint` and `bit` includes. Its catalog
contract uses:

```json
{
  "parameterPassing": ["const-buffer", "value", "value", "value"],
  "nativeArgumentOrder": [4, 0, 1, 2, 3],
  "borrowParameter": "input"
}
```

The order indexes expanded arguments: `[values.data(), values.size(), scale,
negative, bias]`. It is not a source-expression evaluation order. The checker
asserts the exact reordered native signature; the emitter uses the same
expansion/permutation convention for the call. Ordinary source code is simply
`Weighted(values, scale, negative, bias)` and does not allocate or free a native
buffer. The wrapper lends its array-value snapshot for the call only. Existing
source argument evaluation and value-copy rules are unchanged.

Both scalar types and argument placement are bound into the private proof;
changing either requires a fresh check. Duplicate, missing or out-of-range order
indices are rejected. Native overload discovery and implicit-conversion ranking
are still outside the verified profile.

The catalog retains `safety: "trusted"` because a verified memory-borrow contract
does not prove all native behavior. `effects: "stateful"` is conservative; the
integration does not manufacture a purity proof. `safety: "verified"` is still
rejected rather than interpreted as a self-authenticating assertion.

Invoke the driver with the explicitly selected checker:

```sh
pomeranian -frontend /path/to/checked-frontend \
  -cpp-bindings adapters/bindings.json -koichiro /path/to/koichiro program.kirsrc
```

No installed checker is silently substituted. Header paths resolve relative to
the catalog directory and may not escape it through symlinks. The current
profile rejects explicit pointer-width/data-model overrides; cross-target
verification needs a richer compilation contract.

## Checking an intrusive list in a native adapter

Place both comments above a single C++ import. Use the names from the
native implementation.

```ts
// @counted_by(input: count)
// @list PomeListNode { link: next }
// @drains(head)
import cpp { Sum } from "checked"

function result(): uint64 {
  return Sum([9, 11, 13, 9])
}
```

The scalar-result adapter declares `PomeListNode` locally with a
`PomeListNode*` field named `next`. Its native `@mem` annotation identifies the
node allocation and deallocator. The drain is a native function-scope
`for` loop that starts at `head`, checks its cursor against `nullptr`,
and advances using the saved link. Each iteration first saves the link,
can accumulate fixed-width scalar fields into scalar locals, and ends by
freeing the current node. Write the link read and release on separate lines.
Pomeranian rejects branches, early exits, and
rewrites of the saved pointer in the drain. List storage and ownership stay
inside the C++ adapter.

Koichiro checks the frozen adapter and the generated C++. Before accepting an
annotated adapter, the driver requires Koichiro to reject two separate static
controls at the specified drain loop. One omits the list declaration and
the other removes the node release. See the [runnable fixture](../examples/koichiro-checks/intrusive-list/main.kirsrc)
and the [verification record](verification/kenbi-list.md).

## Checking native mutexes and guarded access

```ts
// @counted_by(input: count)
// @lock_class(before: read_guard)
// @lock_class(after: write_guard)
// @lock_order(read_guard < write_guard)
// @guarded_by(Counter.value: mutex)
import cpp { Sum } from "checked"
```

Each `@lock_class(local: class)` names a native local declared as
`pthread_mutex_t local = PTHREAD_MUTEX_INITIALIZER`. Pair two distinct
classes with `@lock_order(first < second)`. Use direct
`pthread_mutex_lock(&local)` calls, one per ordered mutex. The declared
order applies whenever the two locks are held together.

`@guarded_by(Record.field: mutex)` names a fixed-width scalar field and
a sibling `pthread_mutex_t` first field. The adapter defines the struct locally,
starts its brace initializer with `PTHREAD_MUTEX_INITIALIZER` and uses direct
`pthread_mutex_lock(&instance.mutex)` and `pthread_mutex_unlock` calls.
Koichiro can identify the local instance as unshared. To check the declared
guard even in that case, the verifier also analyzes a copy with static storage
for the instance. The copy must pass with the locks present. Removing the
lock and unlock must then produce an unguarded access on the named field.
Only the checker sees these copies. The executable retains automatic storage.
The guarded field and lock order can also be checked separately.

The hosted adapter uses the native POSIX header and the compiler enables
`-pthread` when building it. Koichiro checks the frozen native adapter and the
generated C++ translation unit with file-wide lock checking. Reversed
acquisitions and an unprotected field access are exercised only by the
checker. The driver matches the order advisory against the declared
classes and generated source location before accepting the report.
See the [runnable fixture](../examples/koichiro-checks/native-locks/main.kirsrc)
and [verification record](verification/kenbi-native-locks.md).

## Checking a lock hand-off between native helpers

Place all three comments above one checked C++ import.

```ts
// @counted_by(input: count)
// @acquires(enter_counter: target->mutex)
// @requires_lock(read_counter: reader->mutex)
// @releases(leave_counter: owner->mutex)
import cpp { Sum } from "checked"
```

The names before the colons are native helper functions. Each helper takes
one pointer to the same record type. The expression after each colon names
that helper's parameter and the record's mutex field. The record is defined
in the adapter header and contains a `pthread_mutex_t` first field followed
by fixed-width scalar fields. The adapter creates a local instance with
`PTHREAD_MUTEX_INITIALIZER`, binds a const pointer to that instance and passes
it directly to all three helpers. This profile binds each scalar payload field
to the record's single mutex. The checked snapshot carries one
`@guarded_by` annotation per field, including when imports reuse the adapter.

Koichiro checks that the acquisition and release helpers fulfill their contracts
on return and that the protected call occurs with the same mutex held. This
profile covers hosted POSIX mutexes scoped to the adapter call. The source
interface remains a scalar result and a read-only buffer.
See the [runnable fixture](../examples/koichiro-checks/lock-handoff/main.kirsrc)
and [verification record](verification/kenbi-lock-handoff.md).

## Checking a non-local jump contained in a native adapter

```ts
// @counted_by(input: count)
// @longjmps(recover)
// @longjmps_to(recover: target)
import cpp { Sum } from "checked"
```

Both comments name the same inline native helper. Its first parameter,
`std::jmp_buf& target`, is the destination. The helper directly calls
`std::longjmp(target, status)` with a positive integer literal. A single
boolean parameter can conditionally enable the jump.

The adapter declares a local `std::jmp_buf` at function scope. Its
`if (setjmp(buffer))` branch returns the recovery value. The normal path
calls the helper directly with that buffer and then returns a scalar.
Keep computation before the landing. The profile limits the tail to
these operations so the code can jump back without intervening writes
to the adapter's automatic variables.

The jump begins and lands inside the frozen native adapter. Pomeranian
checks the generated C++ along with checker-only controls for an
undeclared jump and an unknown destination. See the
[runnable fixture](../examples/koichiro-checks/contained-jump/main.kirsrc)
and the [verification record](verification/kenbi-contained-jump.md).

## Checking a native byte-buffer resize

```ts
// @counted_by(input: count)
// @realloc(storage: grown)
import cpp { Sum } from "checked"
```

The names identify the local `malloc` owner and the fresh
`realloc(storage, size)` result. The adapter declares byte pointers
and uses positive decimal byte counts in the signed 32-bit range.
The supported resize sequence tests the result for null before using
either pointer. Success transfers ownership to the result. Failure
keeps the original allocation live. The adapter finishes with one
`free(storage)` of the surviving buffer.

The compiler keeps the native `@realloc` comment in the emitted C++.
For verification it disables the marker in both the frozen adapter and
the generated translation unit. Koichiro must reject an early use of the
old pointer and a missing release in separate static controls. Place
the annotation on the Pomeranian import. The verifier rejects a native
header that adds its own `@realloc` marker.
See the [runnable fixture](../examples/koichiro-checks/native-realloc/main.kirsrc)
and the [verification record](verification/kenbi-native-realloc.md).

## Checking two distinct objects at a native call

```ts
// @counted_by(input: count)
// @distinct(combine: left, right)
import cpp { Sum } from "checked"
```

The private inline helper `combine` takes two const pointers to the same
fixed-width scalar type and returns a scalar. Declare a native `@borrows`
contract for each pointer. The adapter calls the helper with the direct
addresses of initialized local scalars. The verifier checks the helper's
borrow contracts and requires Koichiro to reject both a repeated address
and two pointers whose relationship is unknown in checker-only controls.

See the [runnable fixture](../examples/koichiro-checks/native-distinct/main.kirsrc)
and the [verification record](verification/kenbi-native-distinct.md).

## Checking a reference-counted native type

```ts
// @counted_by(input: count)
// @refcounted NativeBuffer { count: refs, retain: retain_buffer, release: release_buffer, destroy: destroy_buffer }
import cpp { Read as read } from "buffers"
```

Put the comment on a single checked `import cpp` selection. The native
header provides a top-level struct with plain scalar fields and an integer
counter, plus inline `void(NativeBuffer*) noexcept` lifecycle functions.
`count`, `retain` and `release` are required. Supply `destroy` when release
calls a separate destroy helper at zero. Counted pointers stay in C++.
Pomeranian callers pass existing fixed scalar arrays and receive a scalar.

The compiler emits the comment beside the struct in the frozen header.
Identical declarations for the same native type and header share one
annotation. Conflicting declarations are rejected. The verifier requires
Koichiro to prove the implementation and to report `COUNT_LEAK` when a
checker-only function retains a borrowed parameter and exits without
returning the share.

See the [runnable fixture](../examples/koichiro-checks/native-refcounted/main.pome)
and the [verification record](verification/kenbi-native-refcounted.md).

## Reviewing a native release

```ts
// @counted_by(input: count)
// @unsafe(free(storage))
import cpp { Sum } from "checked"
```

Apply the annotation to one imported inline adapter. The name identifies
the pointer in a direct `free(storage);` or `std::free(storage);` statement
on its own line. The adapter still needs a verified ownership flow, and
Koichiro must report `DOUBLE_FREE` on the annotated line in a checker-only
control that repeats the release.

The generated C++ carries `/* @unsafe */` on the release for review. The
compiler checks the frozen adapter and the generated translation unit with
the marker disabled. A separate check on the marked adapter must report
`STALE_UNSAFE` at the release and zero safety vouches, confirming that the
marker suppresses no findings. Place the annotation on the Pomeranian
import. The verifier rejects `@unsafe` written directly in a verified
native header.

See the [runnable fixture](../examples/koichiro-checks/manual-release-review/main.kirsrc)
and the [verification record](verification/kenbi-unsafe-review.md).

## Verification and frozen input

The driver validates ordinary KIR/type/ownership contracts first, without
authorizing the pending import. It then copies each required header into a
private C++ translation unit. Merely including a header can expose declarations
without making Koichiro verify its implementation, so include-only reports are
not sufficient.

The integration checks both outputs:

- Normal JSON diagnostics: no findings or unsafe vouches, no trusted frontier,
  and every memory-relevant implementation adopted and verified. Zero checked
  implementations is not success. The requested function needs a verified flow.
- Contract-set JSON: the exact function and native parameter need one inline
  `@borrows` contract with `implementationSeen: true` and `status: "verified"`.
  `declared`, `unchecked`, `green`, `red` and overlay-only claims are rejected.

Exact function-pointer type assertions additionally check signature and
`noexcept`. The checker receives C++20 arguments and a private empty compilation
database, so an unrelated discovered compilation database cannot silently
change this check. This is the classic ownership/borrow checker, not Koichiro's
configured C++ effects, protocols, real-time or manual-block verification.
The catalog directory is not added to the verifier's include path, so a local
file cannot masquerade as one of the allowed standard headers through that path.

The accepted header body is frozen inside the process-local proof and emitted
into generated C++, once per header, instead of reopening that header later.
`#pragma once` is removed for the inlined translation-unit body. The generated
source includes verification markers and root-header/checker SHA-256 values.
`kir.CPPImportEvidence` additionally returns the profile, native identity,
parameter, checked/verified memory-function counts and diagnostic/contract-report
digests. These are audit/change
records, not cryptographic authentication of the selected checker.

Verification snapshots are limited to 1 MiB per regular header and 8 MiB total.
Checker binaries are limited to 64 MiB; report buffers and subprocess lifetimes
are bounded. Headers and the checker are checked for changes during the run.
Private verification files are removed on success and failure. Imports from one
header share its diagnostic and contract reports within a generation.
Exclusivity, returned-pointer, nullability and intrusive-list contracts also run static controls.

## Conservative leaf envelope

The initial envelope admits inline function definitions, not global variables,
external declarations or persistent/static/thread-local storage. Low-level
`const_cast`, `reinterpret_cast` and `dynamic_cast` forms are rejected rather
than assigned an unsupported safety guarantee. The envelope check is
conservative and is not a replacement for C++ parsing or Koichiro analysis.
The lock hand-off profile also admits one data-only mutex record definition.
The reference-count profile admits the scalar struct definitions named by
its source contracts.

Only unconditional canonical includes of `cstddef`, `cstdint`, `bit`,
`type_traits`, `utility`, `cstdlib`, `array` and `limits` are admitted.
Verified native mutex adapters can also include `pthread.h`.
Verified contained-jump adapters can include `csetjmp`. Local
includes, macros/conditionals, reserved/context-sensitive identifiers containing
`__`, line continuations, raw strings and alternative preprocessing/bracket
tokens are outside this profile. Checks can conservatively reject these forms
inside comments too. Richer headers require future dependency/context support;
they are not silently verified using different preprocessing assumptions.

Standard headers and the compiler/runtime remain toolchain assumptions.
The verified axes cover modeled operations in the checked translation unit.
The external contract still covers application semantics, blocking and
allocation, exception behavior, machine code, linkage and ABI portability.
Unsupported cases may still use the existing explicitly trusted import path;
that does not make them verified. No new unchecked source manual-memory block
is introduced.

## KIR transport and library output

KIR carries `requireKoichiro: true`. Successful verification attaches a private
binding-specific authorization that cannot be supplied through JSON. Changes
to the native binding, type or passing contract invalidate it. Ordinary
library-wrapper renaming preserves native identity and is allowed.

`-emit kir` retains the obligation, but serialization deliberately drops the
authorization and frozen body. Thus `kir.Decode`/ordinary emission rejects
that transported request until it is reverified. An in-process consumer may
unmarshal into `kir.Module`, call `kir.VerifyCPPImports` with explicit checker
and include root, and only then validate/emit it. Public JSON evidence is never
accepted as authorization. Automatic standalone verified-KIR loading is not yet
a CLI feature.

Source modules and selected scalar C++/C public exports can use these imports
privately. No pointer/owner ABI is added to their public interface. Executed
comparisons, compiler memory checks, exclusions and negative controls are
recorded in [compiler verification](koichiro-compiler-verification.md).
