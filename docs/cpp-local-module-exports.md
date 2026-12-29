# Local source export clauses

Source modules can publish existing functions and typed constants with a local
export clause. The original declaration remains private unless selected by an
export declaration or clause.

```ts
// settings.kirsrc
export { Width as Size, add as advance };
const Width: int64 = 4;
function add(value: int64, step: int64 = Width): int64 {
  return value + step;
}
```

```ts
// api.kirsrc
import { Size, advance } from "./settings.kirsrc";
export { Size, Size as Width, advance };
```

```ts
// main.kirsrc
import { Width, advance } from "./api.kirsrc";
type Row = [Width]int64;
function result(): int64 { return advance(38); }
```

Clauses may appear before or after declarations and imports. Each selected
name must refer to a plain module function, a capture-free module function value,
an explicitly typed compile-time constant or a [concrete alias](cpp-imported-module-types.md). Imported names can be published
again, including imports from supported standard modules. Defaults retain their
defining-module context. Exported constants retain their exact types and folded
values for imported-derived constants, array extents and function defaults.
Fixed aggregates and owning strings keep independent value copies and automatic
C++ cleanup.

One declaration can have several different public aliases. Repeating a public
name is an error even when both selections refer to the same declaration.
Conflicts with direct exports or export-from clauses also reject compilation.
An unselected private name stays private; block-local variables, unknown names,
resource/nominal aliases, unsupported overload groups, value methods and direct native
binding declarations cannot be published with this syntax. Use a plain source
wrapper when an unsupported declaration needs an explicitly supported API.

Export-from clauses do not create local bindings. A forwarding module can
therefore have a private constant with the same spelling as a forwarded public
name and publish both under separate aliases:

```ts
export { Size as Public } from "./settings.kirsrc";
const Public: int64 = 99;
export { Public as PrivateValue };
```

The public forwarded constant and private local constant retain separate values.

Local clauses publish source-module APIs. They do not produce native C++/C
public wrappers or constant variables. Entry-module `export function` and
`export c function` declarations remain the explicit native-library interface.
A source module containing only local clauses and private definitions does not
by itself become a native library API. Source-file loading is required;
stdin-only local publication is rejected.

Local export lists and default exports share a limit of 256 clauses per
module. Source dependencies do not count toward this limit. A clause selects
at most 256 names. Existing file, graph,
declaration and per-value folding limits continue to apply. These compiler
guards do not establish total-build memory, runtime allocation or execution-time
bounds. No runtime initialization, manual memory API or new KIR operation is
introduced. [Type-only local lists and wildcard forwarding](cpp-star-module-exports.md)
are also supported. [Default publication](cpp-default-module-exports.md) uses
the same checked declarations. [Named generic functions](cpp-module-generics.md)
can also be published, retaining their type parameters and constraints.
[Ordinary overload groups](cpp-module-overloads.md) can be published as a single
source name, retaining exact-type calls and contextual function references.
[Namespace imports](cpp-namespace-imports.md) and
[namespace publication](cpp-namespace-exports.md) are supported. Runtime namespace
objects and resource/nominal alias contracts remain unsupported.

`TestCPPFrontendLocalModuleExports` compares complete results against independent
handwritten Go, checks stable KIR and defining-function identity, validates
separate C++/C entry wrappers and scalar freestanding-profile composition, and
checks compiler cleanup for accepted/rejected module graphs. Koichiro runs before
C++ compilation; ASan/UBSan and Valgrind exercise compiler and generated programs.
Executed results and LSan availability are recorded in
[compiler verification](koichiro-compiler-verification.md).
