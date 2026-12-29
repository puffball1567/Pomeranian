# Single inheritance and local base references

Declare the base class first. Mark a replaceable method with `virtual` and its
implementation in a derived class with `override`. This program returns `42`.
The base reference observes the update to `item.id` and calls the derived method.

```ts
class Base {
    id: int64;
    virtual score(): int64 { return this.id; }
}

class Scaled extends Base {
    factor: int64;
    override score(): int64 { return this.id * this.factor; }
}

function result(): int64 {
    let item = new Scaled(13, 3);
    const view: CppRef<Base> = item;
    item.id++;
    return view.score();
}
```

## Construction, lookup and lifetime

- When the base declares no constructor, the implicit derived constructor
  takes inherited fields in declaration order, then the derived fields.
  Inherited `readonly` fields keep their write restrictions.
- When the base declares a constructor, the implicit derived constructor
  takes only the derived fields. The base is default-initialized first,
  then each derived field from its argument or its default initializer.
  This is C++ aggregate initialization with the base element omitted
  ([dcl.init.aggr]/5): `new Derived(a)` corresponds to `Derived{{}, a}`.
- An explicit derived constructor may begin with `super(...)` or
  [delegate](cpp-class-constructor-delegation.md) to another constructor in
  the same class. Without either, it default-initializes the base, as C++
  does for a base omitted from the mem-initializer list
  ([class.base.init]/9). The `super` arguments
  select an overload of the base constructor and can use destructured
  parameters. Base construction runs once, before derived field defaults
  and constructor property assignments. Derived initializers can read
  inherited fields, and writes to inherited `readonly` fields are rejected.
- A local `const view: CppRef<Base> = item` requires a named instance created
  with `new` in the current or an enclosing scope. An unrelated class with
  identical fields cannot serve as the derived class. The view exposes only
  base fields and methods. Assigning to a field through the view is an error.
- An override must match the method's parameter types, arity and result.
  Inherited methods that call a virtual method on `this` also see the override.
  Each view has one statically known concrete receiver. The frontend checks
  member lookup against the base, then specializes calls for that receiver
  before KIR record lowering. Creating the view allocates no storage and
  takes no snapshot. An ordinary method still reads a by-value receiver.
- A [scoped destructor](cpp-class-destructors.md) runs for the derived part
  before the base part. A return from the derived destructor still reaches
  base cleanup. The base destructor sees final base fields and uses base
  dispatch. A derived class without its own destructor inherits base cleanup.
- Koichiro checks generated code before native compilation. Cleanup guards
  additionally require file-wide reference checks.

```ts
class Base {
    readonly id: int64;
    constructor(id: int64) { this.id = id; }
}

class Adjusted extends Base {
    value: int64 = this.id + 4;
    constructor(id: int64) { super(id); }
}

function result(): int64 { return new Adjusted(38).value; }
```

Implicit base initialization behaves as `super()`. It requires a base
default constructor ([class.default.ctor]): an explicit constructor whose
parameters all have default arguments or, for a base without constructors,
a default initializer on every base field. A base without one is rejected
with a request to call `super(...)`. Several matching constructors are
rejected as ambiguous. C++ would leave scalar fields of such an aggregate
base uninitialized; Pomeranian requires definite initialization instead.

```ts
class Base {
    readonly id: int64;
    constructor(id: int64 = 7) { this.id = id; }
}

class Implicit extends Base {
    first: int64;
    extra: int64 = this.id + this.first;
}

class Omitted extends Base {
    value: int64 = this.id + 1;
    constructor(n: int64) { this.value += n; }
}

function result(): int64 { return new Implicit(2).extra + new Omitted(3).value; }
```

```cpp
struct Implicit : Base { std::int64_t first; std::int64_t extra = id + first; };
struct Omitted : Base {
    std::int64_t value = id + 1;
    explicit Omitted(std::int64_t n) { value += n; }   // Base() runs first
};
// new Implicit(2) is Implicit{{}, 2}
```

An explicit or implicit base initializer with a destructible base requires
a nonthrowing derived constructor. Successful construction transfers the base cleanup
obligation to the derived object.

## Verification

The [explicit constructor source](../internal/cppfrontendtest/testdata/class_base_constructors/main.pome)
and [handwritten C++20 reference](../internal/cppfrontendtest/testdata/class_base_constructors/reference.cpp)
exercise base overloads and defaults, argument evaluation, destructured
parameters, derived field initializers, virtual dispatch and cleanup order.
On Linux x86-64, all 64 inputs matched the C++ reference with Clang at O0
and O2, GCC, ASan/UBSan at O0 and O2, LSan and Valgrind at O0 and O2.
Nine invalid source cases were rejected. Koichiro checked both the frontend
and the native test translation units before compilation. The checker and
C/C++ frontend hashes are in the [Koichiro v0.6.0 verification record](verification/koichiro-v0.6.0.md).

```sh
KIR_KOICHIRO=/path/to/koichiro go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendClass(BaseConstructor|Inherit)' -count=1 -timeout=25m -v
```

The [base default-construction source](../internal/cppfrontendtest/testdata/class_base_default_constructors/main.pome)
and [handwritten C++20 reference](../internal/cppfrontendtest/testdata/class_base_default_constructors/reference.cpp)
cover an implicit derived constructor with and without its defaulted field,
a derived constructor without `super(...)`, delegation to such a
constructor, and a base without constructors whose fields all have
defaults. The reference uses aggregate initialization (`Implicit{{}, n}`)
and constructors with the base omitted from the mem-initializer list. The
traces cover base and member initialization order and destructor order.
All 64 inputs matched on Linux x86-64 with Clang at O0 and O2, GCC,
ASan/UBSan at O0 and O2, standalone LSan and Valgrind at O0 and O2.
The rejection test covers a base without a default constructor (explicit
or field-order), a constructor that requires an argument, an ambiguous
default constructor, a late `super(...)` and a wrong implicit arity.

```sh
go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendClassBase' -count=1 -timeout=25m -v
```

The [implicit-constructor source fixture](../internal/cppfrontendtest/testdata/class_inheritance/main.pome)
and [handwritten C++20 reference](../internal/cppfrontendtest/testdata/class_inheritance/reference.cpp)
exercise two derived types, calls through a base reference, nested virtual
calls, writes after binding, early return, handled errors and destructor order.
The C++ reference uses native virtual methods and a virtual destructor.
See the [toolchain and results](verification/koichiro-v0.4.3.md#single-inheritance-follow-up)
for the comparison, rejection and memory checks.

## Limits

The current subset covers one direct base, scalar fields and distinct,
non-generic instance methods with scalar parameters and scalar or void results.
A throwing derived constructor with a destructible base requires support for
partial-construction cleanup. Accessors, overloaded instance methods,
multilevel and multiple inheritance remain open. Views cannot be copied,
returned or passed as arguments. Selecting an unknown derived type at runtime
and exposing C++ class layouts or vtables across an ABI boundary remain open.
Use a hosted build. The current `-freestanding` signature check rejects the
generated class factories.
