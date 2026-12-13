# Scoped class destructors

Define `destructor()` to run cleanup when a local instance leaves its scope.
The following program prints `3`, `1` and then the result `42`, each on its
own line. The last object constructed is the first one destroyed.

```ts
import { println } from "std/console";

class Ticket {
    constructor(public id: int64) {}
    destructor() { println(this.id); }
}

function result(): int64 {
    const first = new Ticket(1);
    let second = new Ticket(2);
    second.id++;
    return 42;
}
```

The body reads the final field values. In contrast, ordinary `defer` captures
its arguments when the statement executes. Each successful declaration
registers one cleanup. Leaving a block, returning, taking a loop jump or
unwinding to a catch handler runs the registered cleanups in reverse order.

## Current scope

- Use a local `let` or `const` initialized directly with `new`. The class
  can have scalar fields, constructors and read-only methods. The destructor
  takes no arguments and may specify `: void`. It cannot propagate an error.
  A constructor that propagates a source error is also unsupported.
- Use individual fields as values. Whole-object copies, replacements,
  transfers, container storage, temporary receivers and explicit calls to
  the destructor are rejected. User-defined copy and move operations,
  non-scalar fields and multiple inheritance remain open.
  [Single inheritance](cpp-class-inheritance.md) supports derived-before-base
  cleanup with implicit field-order constructors.
- The frontend checks class identity before lowering to record storage.
  KIR marks the cleanup as a deferred call with `destructor: true` directly
  after the local declaration. The C++ backend creates a noncopyable,
  nonmovable scope guard that refers to that local. Its native destructor
  calls the source body with the final scalar record before storage expires.
  The record itself has no custom C++ destructor or exported class ABI.
- The compiler requires Koichiro with reference checks for generated units
  containing these guards. Exiting the process without C++ stack unwinding
  is outside the cleanup guarantee.

## Verification

The [source program](../internal/cppfrontendtest/testdata/class_destructors/main.pome)
and [handwritten C++](../internal/cppfrontendtest/testdata/class_destructors/reference.cpp)
produced identical construction, mutation, cleanup and return traces for
64 inputs from −32 through 31. The test covers early return, nested scopes,
normal loop exit, `continue`, `break` and a source error caught by the caller.
It also verifies that a missing checker blocks output. Twelve invalid source
programs were rejected. The [checker record](verification/koichiro-v0.4.3.md)
lists the toolchain and memory checks.

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendClassDestructor' -count=1 -timeout=25m -v
```
