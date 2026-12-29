# Hosted copied-data tasks

Pomeranian can start a native asynchronous operation, copy its handle and retrieve
its copied data result. This is a partial hosted concurrency profile, not general
shared-state concurrency or a goroutine implementation.

```ts
function increment(value: int64): int64 {
  return value + 1
}

function result(): int64 {
  const job: Task<int64> = startTask(increment, 41)
  const copy = job
  const first = taskJoin(copy)
  const again = taskJoin(job)
  if (first.ok && again.ok) {
    return first.value + again.value
  }
  return 0
}
```

## Operations and lifetime

`startTask(worker, argument, ...)` accepts a direct, nongeneric function
reference followed by one to eight arguments, one for each worker parameter,
and the worker returns one result. Like `std::async`, each argument is copied
into the asynchronous operation; the copies are made left to right before the
worker starts. Results can contain concrete booleans,
fixed-width integers, float32/float64 values, fixed arrays and structural records
recursively containing those data types. Arguments accept the same copied data
or a synchronized [Channel<T>](cpp-channels.md) or [Atomic<T>](cpp-atomics.md#shared-atomic-storage)
handle. Argument/result types
need not match. The resulting type is `Task<Result>`. Copied data is a snapshot:
later caller mutation does not affect the worker. Channel copies instead share
synchronized communication and Atomic copies share one scalar updated with
atomic operations. See [copied task data](cpp-task-data.md).

`taskHas(job)` reports whether the handle has an associated operation. It is
**not** a completion/readiness test. `taskJoin(job)` waits when necessary and
returns `{ok: boolean; value: Result}`. A valid handle retains the same result
across repeated joins and handle copies. A contextual `null` creates an empty
handle; joining it returns `ok: false` and the zero/false payload. Test presence
with `taskHas`, not equality with `null`.

Starting a task catches native allocation and thread-start system errors and
returns an empty handle. Checked joins handle an empty/future-error state. This
does not define recovery from arbitrary worker exceptions or scalar arithmetic
errors: ordinary source arithmetic rules and preconditions still apply.

Handles are automatically managed, copyable values backed by
`std::shared_future<T>` and `std::async(std::launch::async, ...)`. Assignments,
returns and conditionals can share the operation. Rebinding a by-value parameter
does not rebind the caller's variable. Read-only parameters can borrow the
handle without an additional shared-state copy.

The final handle's destruction waits for the asynchronous operation to finish,
even if no join was requested. Reassignment and scope exit can therefore block.
There is no detach, explicit free, cancellation or manual release API. Tasks
cannot outlive automatic state cleanup as detached background work. A worker
that never terminates can prevent final cleanup from completing.

## Control flow

A loop or switch can retain, copy, replace or clear a local task handle.
The original and a saved copy refer to the same operation until one is
reassigned. A switch can use a scalar result as its subject or case label.
A skipped label never starts or joins a task.

```ts
function drain(job: Task<int64>): int64 {
    let total = 0;
    while (taskHas(job)) {
        const saved = job;
        job = null;
        const result = taskJoin(saved);
        switch (result.ok) {
            case true: total += result.value; break;
            default: break;
        }
    }
    return total;
}
```

Use `taskHas(job)` to test for an associated operation. A task itself is
neither a boolean condition nor a switch subject. A join can wait for its
worker even when it appears in a guard. Leaving a case or continuing a loop
destroys its locals and can release the final handle. See the
[handwritten C++ comparison](verification/control-values.md).

## Worker boundary

After ordinary type checking, KIR checks every function transitively reachable
from each task worker, including calls and declarations in untaken branches.
The current closed profile permits copied data and synchronized handle
parameters, copied data locals, channel and atomic operations,
ordinary scalar control flow, arithmetic/conversions, supported bit and
saturating operations, scalar bit casts, floating classification/sign/neighbor
operations, and [checked numeric operations](cpp-numeric-workers.md).
Nongeneric helpers can pass/return exact scalar `{ok, value}` and integer
`{overflow, value}` records, including value-only construction and copies.
General scalar/array/record data can also flow through helpers. Helpers may
return `void`; a Task root takes one to eight copied-data or synchronized handle arguments and returns
copied data.
Recursive calls are subject to ordinary program termination/resource limits.

References, owners, strings, general collections, capturing closures, indirect calls,
generic calls, nested task starts and explicit `trap` statements
are rejected in this graph. Aggregates containing non-data payloads remain
rejected. All foreign C/C++ calls are rejected, even when a
catalog marks them pure/trusted: such a contract alone does not establish a
concurrency-safe implementation. These restrictions avoid introducing shared
mutable user state outside synchronized channels and atomic storage; they are not a proof about
arbitrary external code, total execution time or every undefined behavior.

The worker-graph check runs in the KIR validation stage used by the source
driver, not just in the C++ frontend's source-to-JSON stage. Code reaching that
stage successfully is not sufficient evidence that a task worker is accepted.

## Integration, cost and remaining scope

Source-module function imports can transport task-bearing arguments/results;
private helpers are included in worker-graph validation. Native C++ and C export
wrappers can expose scalar operations that use tasks internally. Task handles
themselves are not accepted in public native signatures, callback signatures,
foreign bindings, records, arrays, dynamic collections, captures or generic
specializations. Importing source type aliases is still separate pending work.

Tasks require the hosted heap/thread runtime and are rejected in freestanding
profiles. On POSIX toolchains, compile and link generated programs with
`-pthread`. Shared state allocation, reference counting and native thread
startup are opt-in costs for task-using programs, not a global memory-management
change. This implementation does not promise lightweight scheduling, faster
execution than Go, bounded allocation, bounded cleanup time or real-time
behavior. Thread pools, arbitrary payloads, unrestricted shared mutation,
general synchronization APIs, cancellation, priorities and cross-target
runtime contracts remain work. Channels have their own explicit partial scope.

## Verification

The task tests compare 257 inputs with independent handwritten Go goroutines
using synchronized result publication. Additional workloads cover all nine
payload types, module/private-library composition, repeated joins, by-value
rebinding, automatic final-handle waits, checked allocation failure and rejected
worker graphs. Generated C++ passes Koichiro before native compilation. Executed
modes include Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind
and ThreadSanitizer. Compiler-memory tests separately exercise accepted and
rejected source inputs under ASan/UBSan and Valgrind.

ThreadSanitizer is used only after an independent data-race positive control;
its Linux x86-64 launcher disables address randomization to avoid runtime
layout conflicts. Missing launcher permission or the specifically recognized
runtime-layout limitation is an explicit skip, not a clean race result. LSan
likewise requires its independent leaking positive control; a ptrace limitation
is recorded as a skip, never as leak-free evidence. Actual execution and
limitations are recorded in [verification results](koichiro-compiler-verification.md).

[Floating task/channel verification](verification/floating-concurrency.md)
records exact bit transport, arithmetic, aliases, close/drain and final-state
cleanup for both floating widths.
