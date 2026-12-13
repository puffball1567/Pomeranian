# Public nested classes and class aliases

Native header discovery accepts public nested ordinary classes/structs and
public `using`/`typedef` aliases to them. Alias-qualified constructors, methods,
static functions and nested scoped enums retain the underlying native identity.
Application code uses the existing named-import and automatic-owner interface.

```cpp
namespace storage {
struct Vault {
  class Entry {
  public:
    explicit Entry(std::uint64_t value) noexcept;
    std::uint64_t read() const & noexcept;
    static Entry make(std::uint64_t value) noexcept;
  };
};
}
namespace api { using Item = storage::Vault::Entry; }
```

A discovery selection can name `api::Item::read` or `api::Item::make` directly.
For a constructor, `api::Item::Item` and `api::Item::Entry` both select the
underlying constructor. If the underlying class also declares a member named
`Item`, ordinary signature selection must disambiguate it; discovery never
silently prefers the alias constructor. The constructor selector's result is
`void`, as in existing class selections.

```ts
import cpp { Create, Read, Make, Take } from "vault";

type Entry = CppObject<"vault.hpp", "native_vault::Vault::Entry">;

function Finish(value: Entry): uint64 {
  return Take(value);
}

function result(): int64 {
  const first = Create(uint64(20));
  const second = Make(uint64(22));
  return int64(Read(first) + Finish(second));
}
```

The [complete example](../examples/native-nested-classes/main.kirsrc) and
[selection plan](../examples/native-nested-classes/selections.json) also exercise
mutation, cloning and identity comparisons. Binding generation uses the normal
`pomeranian-bindings -plan ... -I ...` interface. The same contracts can also
be listed as [reviewed project selections](cpp-header-discovery.md#reviewed-project-selections).

## Identity, scope and access

Alias chains retain their lexical declaration scope and leading global
qualification. A class alias can qualify a nested class, member alias or enum.
A private scalar alias used inside a public function signature still resolves
to its ordinary scalar representation.

The catalog uses canonical class identities and native symbols. Selecting an
alias or its canonical public declaration produces the same catalog. There is
no alias-specific runtime wrapper, type box or ownership conversion. Existing
move-only owners, inferred read/mutable borrows and consuming arguments retain
their existing semantics; clones remain independent native operations.

Every enclosing class's access is carried into nested declarations. A public
member inside a private/protected class remains inaccessible. Selecting through
a private alias also rejects, including a private alias used to qualify an enum.
Additional declaration queries capture the real enclosing declaration tree;
they do not reinterpret a nested class as a namespace and lose its access rules.
All captures share the existing two-minute deadline, 64 MiB byte budget and
bounded declaration/alias inventories. No persistent AST cache is introduced.

## Namespace aliases

A C++ namespace alias can qualify an explicit discovery selection. For
example, with `namespace facade = api;` in the header, the selector
`"symbol": "facade::Item::read"` can publish the method as `Read`.
Constructors, static factories and nested scoped enumerators use the same
qualification. A plan can combine chained namespace aliases with ordinary
class aliases, including aliases reached through an inline namespace.

Clang resolves the qualifying type in the header and reports the declaration
ID in the same dump as the enclosing class tree. The catalog retains the
original class identity even when Clang's displayed type name omits an inline
namespace. The regular access, lifetime and nonthrowing checks apply.
See the [selection plan](../internal/cppfrontendtest/testdata/native_namespace_classes/selections.json)
and [verification](verification/native-namespace-classes.md).

## Boundaries

This profile covers ordinary public native classes. See
[inherited methods](cpp-class-discovery.md#inherited-methods) for the public
base lookup profile and [inherited scoped enums](cpp-native-enums.md#inherited-scoped-enums)
for enum names exposed by a derived class. General inheritance and arbitrary C++ class-template
discovery remain separate work.
Alias names must denote the supported ordinary class identity; reference/cv
aliases are not additional constructor-selector profiles. A public alias that
exposes an otherwise private native class cannot yet become an owner, because
the catalog emits the canonical class name. That case rejects explicitly.

The native nothrow move/destruction requirements, reviewed effect/non-retention
contracts and mandatory Koichiro verification remain in force. Access extraction
and alias resolution do not certify an imported implementation's safety.

See [executed verification](verification/native-nested-classes.md).
