# Concurrency semantics and atomic references

Pomeranian programs follow the C++20 memory model
([intro.races](https://timsong-cpp.github.io/cppwp/n4861/intro.races)).
Tasks can share only two kinds of storage: synchronized
[channels](cpp-channels.md) and [Atomic<T>](cpp-atomics.md#shared-atomic-storage)
handles. All other task data is copied. Because of this, conflicting accesses
from two threads are always atomic or synchronized, and the program has no
data race.

## Happens-before edges

| Pomeranian | C++20 | Edge |
| --- | --- | --- |
| `startTask(worker, a, b)` | `std::async(std::launch::async, worker, a, b)` | Copying the arguments happens before the worker starts. |
| `taskJoin(job)` | `std::shared_future<R>::get()` | Every effect of the worker happens before the join returns, including relaxed atomic updates. |
| `atomicWait(flag, old, "acquire")` | `wait(old, memory_order_acquire)` | Once the wait observes the release store's value, the waiter is synchronized with that store. |
| `channelSend` and `channelReceive` | mutex-protected queue | A send happens before the receive that returns its value. |

A worker receives one argument for each of its parameters, so it can
take several atomic handles:

```ts
function publish(data: Atomic<int64>, flag: Atomic<boolean>, value: int64): int64 {
  atomicStore(data, value, "relaxed");
  atomicStore(flag, true, "release");
  atomicNotifyAll(flag);
  return 0;
}

function observe(data: Atomic<int64>, flag: Atomic<boolean>): int64 {
  if (!atomicWait(flag, false, "acquire")) { return -1; }
  return atomicLoad(data, "relaxed").value;
}

function result(): int64 {
  const data = new Atomic<int64>(0);
  const flag = new Atomic<boolean>(false);
  const reader = startTask(observe, data, flag);
  const writer = startTask(publish, data, flag, 42);
  taskJoin(writer);
  return taskJoin(reader).value;
}
```

The equivalent C++ passes `std::shared_ptr<std::atomic<T>>` copies to
`std::async`. The reader always returns `42`. The release store on `flag`
happens before the relaxed load of `data`, whatever the thread schedule.

## Conflicting accesses are rejected

Two accesses to the same storage conflict when at least one of them writes.
A data race is two conflicting accesses that are not both atomic and are not
ordered by happens-before. Pomeranian rejects every way of sharing non-atomic
storage with a task while the program is compiled. No C++ is generated for
such a program, so it never runs.

| Attempt | Diagnostic |
| --- | --- |
| `CppRef<T>` or `CppPtr<T>` task parameter | `native alias parameters require direct calls` |
| Closure or other indirect worker | `startTask requires a direct function reference` |
| Closure that assigns a captured `let` | `immediate capture requires an initialized const` |
| String, owner or other non-copied argument | `Task requires a concrete ... value` |
| Non-copied worker local or nested task start | `task worker locals require copied data or synchronized handles` |

Values of data classes, fixed arrays and records are copied when the task
starts. Changes the caller makes afterwards are not visible to the worker.
Conflicting updates through one `Atomic<T>` from several tasks are atomic
operations, so they do not race.

## Atomic references on scalar bindings

The scalar forms (`atomicLoad(x)`, `atomicFetchAdd(x, 1)`, ...) operate on a
local `std::atomic_ref<T>` that exists only for the operation. They meet the
three requirements of
[atomics.ref.generic](https://timsong-cpp.github.io/cppwp/n4861/atomics.ref.generic)
as follows.

- **Alignment.** The generated helper checks
  `alignof(T) >= std::atomic_ref<T>::required_alignment` at compile time.
  `atomicRequiredAlignment<T>()` returns the same trait. Only whole local
  bindings and by-value parameters are accepted. Array elements, record fields
  and pointer elements are rejected.
- **Storage lifetime.** The storage must be an initialized mutable binding.
  Temporaries, constants and names used before their declaration are
  rejected. The reference ends with the expression, so it never outlives the
  binding, including bindings scoped to a loop iteration or a block.
- **Exclusive access.** A value operand such as `x + 1` in
  `atomicStore(x, x + 1)` is read before the reference is created. The
  storage is therefore never accessed atomically and non-atomically at the
  same time. A function that applies atomic operations to a binding cannot
  also hold a `CppRef<T>` alias of a scalar. The expected binding of
  `atomicCompareExchangeRef` must be a different binding from the storage.

```ts
function bump(seed: int32): int32 {
  let x: int32 = seed;
  atomicStore(x, x + 1, "release");      // reads x, then stores atomically
  let expected: int32 = 0;
  atomicCompareExchangeRef(x, expected, 99); // fails and writes x into expected
  return expected;                        // seed + 1
}
```

```cpp
std::int32_t bump(std::int32_t seed) {
  std::int32_t x = seed;
  { const std::int32_t v = x + 1; std::atomic_ref<std::int32_t>{x}.store(v, std::memory_order_release); }
  std::int32_t expected = 0;
  std::atomic_ref<std::int32_t>{x}.compare_exchange_strong(expected, 99);
  return expected;
}
```

## Wait and notification protocols

`atomicWait(handle, old, order)` returns when it sees a value other than
`old`. If the value already differs, it returns immediately. A notification
therefore cannot be lost when it is sent before the waiter blocks, as long as
the notifier first stores a different value. Protocols built on this rule give
the same result under any schedule. Examples are a ping-pong exchange on a
counter whose even and odd values belong to different threads, and a gate
where workers announce their arrival and then wait for a release value sent
with `atomicNotifyAll`. Waiting on a scalar binding is rejected, because no
other thread can change it. Waits accept the load orders (`relaxed`,
`consume`, `acquire`, `seq_cst`). Notifications take no order.

## Verification

Each test below compares a Pomeranian program with a separate handwritten C++20
program compiled by `clang++`. Both must print the same value. Each test also
checks the rejection cases listed above.

| Test | Covers |
| --- | --- |
| `TestCPPFrontendMemoryModelRaces` | Concurrent atomic updates, copied class/array snapshots and channel results from several workers, plus the conflicting-sharing rejections |
| `TestCPPFrontendAtomicRefRequirements` | Required alignment for every payload width, scoped and parameter storage, operand-before-reference order and the alias rejections |
| `TestCPPFrontendAtomicWaitProtocols` | Release stores observed by acquire waits in a ping-pong exchange and an arrival gate with `atomicNotifyAll`, immediate return, empty handles, workers with several handle arguments |

```sh
go test -buildvcs=false -p 2 -parallel 2 ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(MemoryModelRaces|AtomicRefRequirements|AtomicWaitProtocols)$'
```

The generated C++ passes the Koichiro gate before it is compiled. The
programs run under Clang at O0 and O2 with UBSan, under GCC with UBSan, with
ASan/UBSan at O0 and O2, with LSan, and under full Valgrind. The threaded
programs also run under ThreadSanitizer, after a positive control confirms
that it detects a real data race.

Fence synchronization, release sequences and the `seq_cst` total order are
emitted as the corresponding C++ operations but have no differential test of
their happens-before effects yet. Forward-progress guarantees, `std::thread`/`std::jthread`, mutexes, condition
variables, futures with exceptions, and the semaphore, latch and barrier types
are not covered by this page. They need native objects that cannot be moved,
and their throwing operations need an exception policy.
