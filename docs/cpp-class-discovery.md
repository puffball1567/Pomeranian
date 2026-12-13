# Discovering native class operations

`pomeranian-bindings` discovers selected public constructors and methods from
non-template C++ classes/structs, including public nested classes and public class aliases and emits the existing inline-owner catalog
contracts. Types, constness, argument lists and nonthrowing specifications come
from Clang. Safety/effect/non-retention promises remain explicit reviewed inputs.
The generated adapters are syntax-checked by the same Clang before output.

```json
{
  "version": 1,
  "library": "counter",
  "header": "counter.hpp",
  "functions": [
    {
      "name": "Create",
      "symbol": "demo::Counter::Counter",
      "noEscape": true,
      "trustReason": "Reviewed nonthrowing move-only owner."
    },
    {
      "name": "Read",
      "symbol": "demo::Counter::read",
      "noEscape": true,
      "trustReason": "Reviewed synchronous observation with no retained references."
    }
  ]
}
```

Application code uses the generated functions normally:

```ts
import cpp { Create, Has, Read, Add } from "counter"

function result(): int64 {
  let counter = Create(20)
  if (!Has(counter)) { return -1 }
  Add(counter, 22)
  return int64(Read(counter))
}
```

The native object is stored inline in the existing move-only owner. Its C++
destructor runs automatically on scope exit, return, discarded temporaries and
replacement. Calls infer read-only or exclusive mutable borrowing from the
discovered method. Copy/consume checks remain enforced by KIR; application
code does not release or delete the object. This adds catalog generation, not
native `new Counter()`/`counter.read()` syntax. Named imports remain wrappers
such as `Create`/`Read`/`Add`, with inferred result types.

## Overloads and lifetime rules

Copy/move special constructors are excluded from callable import selections:
they implement automatic ownership. Ordinary constructor overloads use the
native signature's `void` result, for example:

```json
"signature": { "parameters": ["u64"], "result": "void" }
```

Method signature selectors list only native arguments, excluding the synthetic
owner receiver. For matching const/nonconst overloads, select explicitly:

```json
"signature": { "parameters": [], "result": "u64", "receiver": "const" }
```

`receiver: "mutable"` selects the nonconst method. `parameterPassing`, when
specified in a selection signature, contains `value` or `const-ref` for each
native argument; it excludes the owner receiver. For example:

```json
"signature": {
  "parameters": ["f64"], "result": "void",
  "parameterPassing": ["const-ref"]
}
```

This selects a constructor taking `const double&`. The generated wrapper takes
an independent scalar value and borrows that snapshot during the native call.
It does not expose a reference to the application's variable. A native class
may retain a copy, but the reviewed noescape contract forbids retaining the
snapshot's address. See [native scalar bindings](cpp-native-scalars.md).
Scoped [native enums](cpp-native-enums.md#native-objects-and-switches) can also
cross constructor/method arguments and value results with their exact identity.
Their const-reference modes borrow the same independent wrapper snapshots.
Lvalue/rvalue-qualified members preserve their exact `&`/`&&` receiver contract;
`&&` consumes the language owner. Qualifier-based overload selection is described
in [native receiver qualifiers](cpp-native-receivers.md).

An ordinary public static scalar function uses the free-function profile,
including its effects and const-reference rules, without a receiver.

Live Clang discovery accepts `noexcept(condition)` on supported instance
methods, [scalar conversion operators](cpp-native-scalar-conversions.md), and
static functions in the existing free-function profile.
The emitted pointer preserves the selected overload's constness and ref
qualifier, and Clang checks that pointer's nonthrowing signature. See the
[computed method verification](verification/computed-method-noexcept-discovery.md).
Static calls with owner and reference bindings are covered by the
[computed value verification](verification/computed-value-noexcept-discovery.md).

Live discovery also accepts computed exception specifications on ordinary
and inherited constructors. Clang checks whether the generated wrapper can
construct the complete owner without throwing using the wrapper's actual
argument categories. This includes initialization of additional members
and bases. Pass the same preprocessor definitions at discovery and build
time. An AST-only catalog requires a resolved exception specification.
[Computed constructor verification](verification/computed-constructor-noexcept.md).

Object constructors and instance methods require `noEscape: true` and stateful
effects. Constness does not establish purity or non-retention. These remain
trusted promises, not automatically inferred Koichiro proofs. The generated owner
prohibits copying even when the underlying native class is copyable. C++ traits
require nonthrowing moves and a public nonthrowing
destructor. Exact constructor invocability and member-pointer signatures are
checked by the real compiler. Incompatible, inaccessible, deleted or
immovable selections reject without partial catalog output.

## Inherited methods

A discovery plan or reviewed project configuration can name an inherited
method through a derived class. For example, `"symbol": "sdk::Owner::read"`
selects a public `read` method declared by a base class.
The receiver in Pomeranian is the derived owner returned by its constructor.
A const method borrows that owner, a mutable method borrows it exclusively,
and an `&&` method consumes it.

The adapter uses a member pointer of the **declaring class** and applies it
to the derived object. C++ adjusts the receiver to the base subobject,
including an accessible virtual base. Static methods take their ordinary
arguments. Overloads require an exact signature when more than one declaration
is visible, as with direct methods.

Discovery considers the name in every base branch, including nonpublic
branches. A derived declaration hides the name in its own base branches.
The selected name must resolve to one declaring class and have a public
path from the receiver. An instance method also requires an unambiguous
base subobject. A shared virtual base meets that requirement even when
several branches reach it. A static method can use a shared declaration
without a receiver conversion.

Lookup follows ordinary, named base classes and rejects competing
declarations from distinct bases when the class leaves the name ambiguous.
C++ dominance rules that choose among distinct inherited declarations
remain outside this profile. Named imports also support
[inherited scalar conversion operators](cpp-native-scalar-conversions.md#inherited-conversion-operators)
and [inherited member operators](cpp-native-operators.md#inherited-member-operators).

[Example project](../internal/cppfrontendtest/testdata/native_inherited_methods/pomeranian.json)
and [verification](verification/native-multiple-bases.md).

### Class using declarations

A class can select a base branch or expose a protected base method publicly
with ordinary C++ syntax such as `using Left::read;`. Select
`"symbol": "sdk::Owner::read"` in the discovery plan or project file and
import the reviewed binding in Pomeranian.

Clang's shadow declarations identify the overloads that remain visible
after hiding by methods defined on the derived class. Chainable `using`
declarations retain the original declaration's parameter types. A class
can refer to a base by its injected class name or by a local type alias. Select
an exact signature when more than one candidate remains. The selected
`using` declaration controls access. Instance calls require an accessible,
unambiguous conversion to the declaring base, and the generated C++ checks
the exact nonthrowing pointer.

[Example project](../internal/cppfrontendtest/testdata/native_class_using/pomeranian.json)
and [verification](verification/native-class-using.md).

### Inherited constructors

For a C++ class that inherits constructors with `using Base::Base`, select
its constructor with the derived name, such as `"symbol": "sdk::Owner::Owner"`.
The same form works through a public class alias, for example
`"symbol": "sdk::Handle::Handle"`. A call to the Pomeranian binding returns
an owning value of the complete derived type.

Clang determines which base constructors remain visible alongside constructors
declared on the derived class. An explicit selector uses the full native
parameter list and a `void` signature result. The original base constructor's
access rules apply. The generated C++ checks whether constructing the
whole derived object is nonthrowing for the wrapper arguments, including
construction of the derived object's additional bases and members.

This profile covers parameterized, ordinary, non-copy and non-move
constructors. Default arguments require their full parameter list, and the
usual reviewed `noEscape` contract applies.

[Example project](../internal/cppfrontendtest/testdata/native_inherited_constructors/pomeranian.json)
and [verification](verification/native-inherited-constructors.md).

### Default construction

Live header discovery supports implicit default constructors and public
constructors defined with `= default`. To select an implicit default
constructor, use the class constructor name and explicitly supply an
empty parameter list in the selection.

```json
{
  "name": "Create",
  "symbol": "sdk::Handle::Handle",
  "signature": {"parameters": [], "result": "void"},
  "noEscape": true,
  "trustReason": "Initializes a fresh native owner."
}
```

`Create()` value-initializes the complete native object as `T()` in
C++. That includes the derived object's bases, member initializers and
zero initialization of an ordinary scalar aggregate. Clang checks the
generated adapter for nonthrowing construction, including implicit or
defaulted exception specifications. Inaccessible, deleted and throwing
construction paths reject, as does an explicit selection that would
require omitting arguments of a parameterized declaration.

[Example project](../internal/cppfrontendtest/testdata/native_default_constructors/pomeranian.json)
and [verification](verification/native-default-constructors.md).

## Current limits

Instance arguments/results accept booleans, all eight fixed-width integers,
float32, float64 and supported scoped native enums, with void results allowed.
Complete ordinary class value results also map to automatic native owners;
free/static factories, method results and alias identities are described in
[native owner results](cpp-native-owner-results.md).
Scalar arguments can use values
or read-only references. Native class arguments accept
[read-only/mutable lvalue references](cpp-native-object-arguments.md) and
[consuming value/rvalue forms](cpp-native-consuming-arguments.md), including
aliases retaining their lexical declaration scope. The
[string](cpp-native-strings.md), [fixed array](cpp-native-value-arrays.md), and
[reference result](cpp-native-reference-results.md) profiles describe the
supported adaptations for those types. Static functions use the
[free value profile](cpp-native-free-values.md). Generic class and member
templates, general inheritance, arbitrary layouts, public owner ABI,
and volatile receivers remain outside this profile.

Public nested class and class-alias selection retain canonical identities and
ancestor access rules. See [nested class discovery](cpp-native-nested-classes.md)
for alias-qualified constructors, static functions, nested enums and limits.

Namespace-filtered Clang queries avoid dumping unrelated standard-library
definitions. Separate target probes and bounded alias queries retain exact
scalar mappings. Consecutive JSON declaration dumps are normalized privately;
the catalog generator's public AST transport still requires one translation
unit. All declaration captures share the existing 64 MiB budget and two-minute
deadline. Ambiguous global record dumps reject conservatively. A Clang
redeclaration query recovers top-level C linkage instead of guessing from name
mangling. No persistent AST cache or manual source-memory syntax is introduced.

The [runnable example](../examples/native-class-discovery/main.kirsrc) and its
[selection plan](../examples/native-class-discovery/selections.json) use
automatically released, checked nothrow native storage. See
[header discovery](cpp-header-discovery.md) for CLI options and
[verification](verification/class-discovery.md) for executed evidence.

Concrete [member templates](cpp-native-member-templates.md) can be bound through
manual catalogs; generic member-template discovery is still separate work.
