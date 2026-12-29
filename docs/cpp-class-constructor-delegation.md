# Constructor delegation

An explicit class constructor can start with `this(...)` to select another
constructor in the same class. Overload resolution and default arguments work
the same way as in a `new` expression. The selected constructor completes
before the delegating constructor's body starts.

```ts
class Counter {
    readonly id: int64;
    value: int64 = 0;

    constructor(id: int64, initial: int64 = 0) {
        this.id = id;
        this.value += initial;
    }

    constructor() {
        this(42);
        this.value++;
    }
}

function result(): int64 {
    const counter = new Counter();
    return counter.id + counter.value;
}
```

The C++ form of this class is a delegating constructor
([class.base.init]/6 in ISO/IEC 14882:2020):

```cpp
struct Counter {
    const std::int64_t id;
    std::int64_t value = 0;
    explicit Counter(std::int64_t id, std::int64_t initial = 0) : id(id) { value += initial; }
    Counter() : Counter(42) { ++value; }
};
```

`this(...)` follows the same rules:

- The target constructor initializes the whole object. Only the
  constructor at the end of the delegation chain evaluates field defaults.
  For a derived class, the chain ends in a constructor that calls
  `super(...)` or default-initializes its base.
- The delegating body then runs on that same object. It reads and writes
  the members in place, and the completed object is the result of `new`.
  No member is copied or decomposed. Move-only members such as `Box<T>` are
  supported.
- The target completes before the delegating body starts. Destruction runs
  once, when the resulting local leaves its scope.
- `this(...)` must be the only initializer call and must come first
  ([class.base.init]/6 requires a delegating mem-initializer to be the only
  mem-initializer). It cannot be combined with `super(...)`.
- Cycles, including cycles through an omitted default argument, are
  rejected. In C++ such a program is ill-formed, no diagnostic required.
- The arguments can use constructor parameters, including destructured
  bindings, but not the receiver. `readonly` fields keep their write
  protection in the delegating body.

The generated C++ does not use native constructors. A class becomes a plain
aggregate and each constructor becomes a factory function. A delegating
factory initializes a local from the target factory, updates that local's
members and returns it. C++17 guaranteed copy elision constructs the
target's result directly in that local. The return uses the implicit move or
named return value optimization, so no member is copied. The output is plain
standard C++20 and relies on no ABI-specific behavior.

```cpp
// constructor() { this(42); this.value++; }
static Counter source_fn_1() noexcept {
    Counter l0 = source_fn_0(42LL);   // target constructor
    ++l0.value;                       // delegating body, in place
    return l0;
}
```

Constructors cannot throw source errors, so there is no partially
delegated object to clean up. A class with a source destructor still
requires scalar fields, and a field cannot embed a class with a source
destructor. A delegating constructor cannot declare parameter properties.
Its target can declare them.

## Verification

The [Pomeranian test](../internal/cppfrontendtest/testdata/class_constructor_delegation/main.pome)
and [handwritten C++20 reference](../internal/cppfrontendtest/testdata/class_constructor_delegation/reference.cpp)
matched for all 64 traces on Linux x86-64 with Clang at O0 and O2, GCC,
ASan/UBSan at O0 and O2, standalone LSan and Valgrind at O0 and O2. The traces
cover argument evaluation, field initialization, mutation and destruction.
Koichiro v0.6.0 checked the frontend and native translation units before
compilation. The checker binary identities are in the
[Koichiro v0.6.0 verification record](verification/koichiro-v0.6.0.md).

The [value-storage fixture](../internal/cppfrontendtest/testdata/class_constructor_delegation_values/main.pome)
and its [C++20 reference](../internal/cppfrontendtest/testdata/class_constructor_delegation_values/reference.cpp)
matched for all 64 inputs on Linux x86-64. The matches cover a nested class,
a record with a fixed array of strings, a dynamic array, early constructor
returns, and isolation of a copied result from later mutations. The generated
C++ passed Koichiro v0.6.0 with zero Red findings before compilation. Clang
at O0 and O2, GCC, ASan/UBSan, standalone LSan and Valgrind matched the
same 64 traces. The frontend rejected the invalid source cases, including
an attempt to mutate a read-only field of an aggregate and an embedded class
with a source destructor.

The [move-only member fixture](../internal/cppfrontendtest/testdata/class_constructor_delegation_owners/main.pome)
and its [C++20 reference](../internal/cppfrontendtest/testdata/class_constructor_delegation_owners/reference.cpp)
use two `Box<int64>` members and a two-level delegation chain. The
reference uses `std::unique_ptr` members and real delegating constructors.
The traces cover argument evaluation, member defaults, the target body,
an early return from the delegating body and in-place updates of the
owners. All 64 inputs matched on Linux x86-64 with Clang at O0 and O2,
GCC, ASan/UBSan at O0 and O2, standalone LSan and Valgrind at O0 and O2.
Koichiro v0.6.0 checked the frontend and both native translation units
before compilation.

```sh
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendClassConstructorDelegation' -count=1 -timeout=25m -v
```
