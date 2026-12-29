# Source namespace imports

Namespace imports qualify the public members of another source file or a
supported standard module. They resolve at compile time to the same declarations
as named imports, retaining defining-file constants, function defaults, symbol
identity and ordinary automatic value cleanup.

```ts
// values.kirsrc
export const Width: int64 = 4;
export type Packet = [Width]uint8;
export default function offset(value: int64 = Width): int64 {
  return value + 1;
}
```

```ts
import Apply, * as API from "./values.kirsrc";
import * as Text from "std/text";

type Bytes = API.Packet;
const Data: Bytes = [0, 1, 127, 255];
function result(): int64 {
  const label: string = Text.trimAscii(" hello ");
  return API.default() + Apply(API.Width) + len(Data) + len(label);
}
```

`API.Function(...)` is an ordinary direct call. `API.Function` may be stored in
a supported typed callback binding. Constant arrays, records and strings use
existing value-copy and cleanup semantics; projections such as `API.Row.text`
compose with constant evaluation. A namespace also exposes a default member,
unlike `export *`, which omits defaults.

[Named generic functions](cpp-module-generics.md) also support qualified calls,
including `API.Function<int64>(value)` and ordinary argument inference. Generic
function values remain unsupported; use a concrete wrapper for a callback.

## Types and bounds

`import type * as Types from "./types.kirsrc"` admits only public types. It may
also follow a type-only default import: `import type Number, * as Types from
"./types.kirsrc"`. Ordinary namespace imports expose both public values and
supported concrete types.

Qualified aliases work in parameter/result types, record fields, array elements,
local/module annotations and local alias definitions. Numeric and complex
aliases use ordinary explicit conversion/construction rules. Array lengths can
combine qualified integer aliases and imported constants, for example
`type Bytes = [Types.Counter(API.Width)]uint8`. An exported array type retains
the extent already resolved in its defining file.

## Current scope

- Namespace imports require source-file loading and the existing relative-path
  or supported `std/` module rules. They add no runtime namespace object, wrapper
  or KIR opcode.
- Namespace roots cannot be shadowed by module, value/type parameter, local,
  destructured, loop, catch or lifted-arrow bindings in this profile. This restriction prevents
  qualified references from silently changing meaning. Ordinary record fields
  and keys may have the same spelling as a namespace root.
- Bare namespace values and computed namespace access (`API["Member"]`) are
  unsupported. [Namespace publication](cpp-namespace-exports.md) and nested
  static paths are supported without namespace runtime objects. Private/missing members
  and value access through type-only namespaces reject with a diagnostic.
- Existing concrete type, publication and module graph limits still apply.
  One importing module
  may bind at most 4096 namespace members in total, including repeated imports
  under different roots. Empty namespaces are allowed.
- These are compiler input guards, not total compiler-memory or runtime heap
  bounds. Freestanding array capacities remain explicit build-profile settings.
- This is source-module qualification, not native C++ namespace declarations,
  C++ header discovery, JavaScript live bindings or package initialization.

## Verification

`TestCPPFrontendNamespaceImports` compares complete scalar, string, fixed-array
and record results with handwritten Go. It covers namespace-qualified defaults,
callbacks, type aliases, conversions, constant bounds, standard modules,
component functions and private-name hygiene. Separate C++/C clients and a
bounded scalar freestanding source profile exercise the same module resolver.
Compiler success/rejection paths and generated programs are checked with Koichiro
before compilation, ASan/UBSan and Valgrind. See
[executed verification](koichiro-compiler-verification.md) for measured results and
LSan availability. Host-native checks do not establish bare-metal execution.
