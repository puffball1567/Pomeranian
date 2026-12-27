# Scalar atomic operations

Pomeranian provides atomic operations on initialized mutable fixed-width
integer and `boolean` bindings. The C++20 backend uses `std::atomic_ref`
with the memory order selected at the call site.

```ts
function result(): int64 {
  let counter: int64 = 20;
  atomicStore(counter, 21, "release");
  atomicFetchAdd(counter, 21, "acq_rel");
  return atomicLoad(counter, "acquire");
}
```

| Operation | Result | Memory orders |
| --- | --- | --- |
| `atomicLoad(storage[, order])` | Stored value | `relaxed`, `consume`, `acquire`, `seq_cst` |
| `atomicStore(storage, value[, order])` | `void` | `relaxed`, `release`, `seq_cst` |
| `atomicExchange(storage, value[, order])` | Previous value | All six orders |
| `atomicFetchAdd`, `atomicFetchSub`, `atomicFetchAnd`, `atomicFetchOr`, `atomicFetchXor` | Previous value | All six orders |
| `atomicCompareExchangeRef`, `atomicCompareExchangeWeakRef` | `boolean`, with `expected` updated on failure | All six on success. Load orders on failure. |
| `atomicCompareExchange`, `atomicCompareExchangeWeak` | `{ exchanged: boolean; observed: T }` | All six on success. Load orders on failure. |
| `atomicThreadFence(order)`, `atomicSignalFence(order)` | `void` | All six orders |

Orders are string literals. Load, store, exchange, fetch operations and
compare-exchange default to `seq_cst`. The six orders are `relaxed`, `consume`,
`acquire`, `release`, `acq_rel` and `seq_cst`. Fences take an explicit order.
Each fetch takes storage, a value of the storage type and an optional order.
Fetch operations accept signed and unsigned 8-, 16-, 32- and 64-bit integers.
Fetch-add and fetch-sub wrap at the storage width. The bitwise fetch operations
apply AND, OR or XOR to the stored value and return the value before the update.
`boolean` supports load, store, exchange and both forms of compare-exchange.
Value operands are evaluated once before the operation starts, so a store can
compute its input from the same binding. Keep integer atomic writes in a
separate function from checked integer parameter
invariants and calls that rely on them. KIR validates this boundary before
native emission.
[C++20 integral atomic reference operations](https://timsong-cpp.github.io/cppwp/n4861/atomics.ref.int)

```ts
function result(): int64 {
  let counter: int64 = 20;
  const first = atomicCompareExchange(counter, 20, 42, "acq_rel");
  const second = atomicCompareExchange(counter, 20, 99, "release", "relaxed");
  if (!first.exchanged || second.exchanged) { return 0; }
  return second.observed;
}
```

`first` has `exchanged: true` and `observed: 20`. `second` has
`exchanged: false` and `observed: 42`. Expected and desired values are
evaluated once in that order. With a single order, failure uses the same
order except that `release` becomes `relaxed` and `acq_rel` becomes `acquire`.
Weak compare-exchange may report failure even when the expected value matches.
[C++20 atomic reference operations](https://timsong-cpp.github.io/cppwp/n4861/atomics.ref.ops#18)

The reference forms take storage, a distinct mutable expected binding, and a
desired value. They accept optional success and failure orders. A failed
comparison writes the loaded value into the expected binding, as
`std::atomic_ref::compare_exchange_*` does.
[C++ parity tests](cpp-parity-audit.md#verification)

```ts
function result(): int64 {
  let counter: int64 = 42;
  let expected: int64 = 20;
  const changed = atomicCompareExchangeRef(counter, expected, 99);
  return changed ? atomicLoad(counter) : expected;
}
```

Thread and signal fences emit `std::atomic_thread_fence` and
`std::atomic_signal_fence` with the selected order.

## Target traits

Use `atomicIsLockFree(storage)` for an individual object. It returns a
boolean, like `std::atomic_ref<T>::is_lock_free()` for a mutable scalar
binding and `std::atomic<T>::is_lock_free()` for a shared `Atomic<T>`.
Querying an empty handle stops the program before any access. The query
takes no memory order, performs no load or store and cannot be used as a
static assertion.

`atomicIsLockFreeChecked(handle)` is an adapter for an `Atomic<T>` that may
be empty. It returns `{ ok: boolean, value: boolean }`. An empty handle
returns two false fields. When `ok` is true, `value` is the result of
`atomicIsLockFree`.

```ts
function result(): int64_t {
  let bits: uint32_t = 0;
  const local = atomicIsLockFree(bits);
  const counter = new Atomic<uint32_t>(bits);
  const shared = atomicIsLockFree(counter);
  const empty: Atomic<uint32_t> = null;
  const checked = atomicIsLockFreeChecked(empty);
  if (checked.ok) { return -1; }
  return (local ? 2 : 0) + (shared ? 1 : 0);
}
```

The generated C++ uses the corresponding `std::atomic_ref<T>` or
`std::atomic<T>` of the selected C++ standard library. When that library's
`is_always_lock_free` is true for the type, the query reduces to true after
any handle check. Otherwise it calls the object's `is_lock_free()` method,
so the answer is the one the target library reports.

Earlier releases returned `{ ok, value }` from `atomicIsLockFree` on an
`Atomic<T>`. Use `atomicIsLockFreeChecked` for that result.

`atomicIsAlwaysLockFree<T>()` returns the selected C++ implementation's
`std::atomic_ref<T>::is_always_lock_free` as `boolean`.
`atomicRequiredAlignment<T>()` returns `std::atomic_ref<T>::required_alignment`
in bytes as `int64`. Both accept any supported scalar payload type and are
constant expressions in `staticAssert`. When lowering a storage operation,
the native compiler checks that the binding's type meets the required alignment.
[C++20 atomic reference traits](https://timsong-cpp.github.io/cppwp/n4861/atomics.ref.ops)

```ts
function result(): uint8 {
  staticAssert(atomicIsAlwaysLockFree<uint8>());
  let flags: uint8 = 4;
  atomicFetchOr(flags, 2, "acq_rel");
  return atomicLoad(flags, "acquire");
}
```

## Freestanding atomics

`-freestanding` accepts atomic operations on mutable integer and `boolean`
bindings, both fences, and the two target traits. Each scalar type used for
storage must be always lock-free on the selected C++ toolchain. Generated C++
checks this at compile time, along with the storage alignment requirement.
Querying a trait alone can report `false`. The record-returning compare-exchange
forms need a record limit of at least two. The reference forms return a boolean.

```sh
pomec build -c -freestanding -freestanding-max-record-fields 2 \
  -o atomics.o examples/freestanding-atomics.pome
```

On the Linux x86_64 build path, `pomec` checks the generated C++ with Koichiro
before native compilation, disables C++ exceptions and audits the resulting
ELF before publishing it.
Undefined symbols or nonempty writable sections cause the build to fail.
For external compilation of emitted C++, use `-ffreestanding -fno-exceptions`.
Run `kir-audit` on the target object when compiling emitted C++ or assembly
outside `pomec build`. [Freestanding source profile](cpp-freestanding-source.md)

## Shared atomic storage

`new Atomic<T>(initial)` creates a hosted handle to one `std::atomic<T>`.
Copying the handle shares the storage, including when it is passed to a
[task](cpp-tasks.md). The last copy releases it automatically. A `const`
handle can still modify its synchronized value. Use an initialized handle
binding as the first argument of each operation.

```ts
function receive(ready: Atomic<int64>): int64 {
  if (!atomicWait(ready, 0, "acquire")) { return -1; }
  const published = atomicLoad(ready, "acquire");
  return published.ok ? published.value : -1;
}

function result(): int64 {
  const ready = new Atomic<int64>(0);
  if (!atomicHas(ready)) { return -1; }
  const job = startTask(receive, ready);
  if (!taskHas(job)) { return -1; }
  atomicStore(ready, 42, "release");
  atomicNotifyOne(ready);
  const answer = taskJoin(job);
  return answer.ok ? answer.value : -1;
}
```

An allocation failure or contextual `null` gives an empty handle. Check it
with `atomicHas`. Operations report an empty handle with `false` or
`ok: false` and a zero-initialized payload.

| Operation on `Atomic<T>` | Result |
| --- | --- |
| `atomicLoad(handle, order)` | `{ ok: boolean; value: T }` |
| `atomicStore(handle, value, order)` | `true` if stored |
| `atomicExchange` and integer fetch operations | `{ ok: boolean; value: T }` with the previous value |
| Strong and weak compare-exchange | `{ exchanged: boolean; observed: T; ok: boolean }`. `ok` reports handle presence, including on a comparison mismatch. |
| `atomicWait(handle, old, order)` | Waits until the value differs from `old`. Returns `true` after observing a change. Accepts load memory orders. |
| `atomicNotifyOne(handle)` / `atomicNotifyAll(handle)` | Notifies at least one or all eligible waiters, respectively. Returns `true` for a present handle. |

The native wait checks for a change and can keep waiting through a change away
from `old` and back. Publish a different value before notifying other threads.
Wait has no timeout. A worker that never sees a change can also block a task
join or final task cleanup. The standalone atomic-reference traits above
describe `std::atomic_ref<T>` on scalar bindings.
[C++20 atomic waiting and notification](https://timsong-cpp.github.io/cppwp/n4861/atomics.wait)

Handles can be passed between source modules. The hosted profile supports
scalar payloads, direct task workers and private source signatures. Shared
atomics in aggregates or captures and native handle ABI remain open.
See the [object query comparison](verification/scalar-parity.md), the
[C++ correspondence table](cpp-pomeranian-correspondence.md) and
[native verification](verification/atomic-operations.md).
