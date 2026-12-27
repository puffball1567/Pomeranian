# Default source publication and imports

A source module may select one default public value. Supported forms reference
an existing module function/typed constant, declare a named or anonymous
function, or declare a typed anonymous arrow.

```ts
const Bias: int64 = 4;
export default function advance(value: int64 = Bias): int64 {
  return value + 1;
}
export const Label: string = "advance";
```

```ts
import Apply, { Label } from "./advance.kirsrc";
function result(): int64 { return Apply(); }
```

`advance` remains a private name in its defining file unless separately
published. Its body and defaults retain that file's context. Default import
names are local aliases; they do not change the defining function or create a
wrapper. Existing declarations may be selected before or after their definition:

```ts
export default Limit;
const Limit: uint64 = 18446744073709551615;
```

`export { local as default }` is also supported. Named forwarding can use
`export { default } from "./module"` or `export { default as Name } from
"./module"`. Imports may use `import Local from`, `import Local, { Named } from`
or `import { default as Local } from`. Public names remain unique; multiple
default publications reject even if they select the same declaration. A local
binding literally named `default` is not allowed.

## Anonymous functions and components

Anonymous functions and arrows receive private names chosen against all input
tokens, preserving existing bindings. They use the same parameter/result/default
checking as ordinary source functions. For example, a component-shaped function
can receive and return a structural record:

```ts
// component.kirsrc
import type { Message } from "./types.kirsrc";
export default (props: Message): Message => {
  return { code: props.code + 1, text: props.text + "!" };
};
```

```ts
import Component from "./component.kirsrc";
function result(): int64 {
  const next = Component({ code: 4, text: "hello" });
  return int64(next.code);
}
```

This is ordinary typed function/record composition. It adds no renderer, JSX,
framework, runtime dispatch object or manual memory operation. Owning strings
and records keep their existing automatic value cleanup and copy semantics.

## Type defaults and star forwarding

Concrete aliases may be defaults through typed lists:

```ts
type Message = { code: int16; text: string };
export type { Message as default, Message };
```

`import type Packet from "./types.kirsrc"` selects that alias. A combined
type-only clause can select the default and other named types; every selected
binding must be a type. Ordinary imports can also select a default type. Types
remain transparent and introduce no runtime value binding. `export default
TypeAlias` requires a value and rejects a type-only alias; use a typed list.

Both `export *` and `export type *` omit defaults. Explicit default forwarding
preserves declaration origin and the existing conflict rules. A named public
declaration remains available to stars even when it is also the default.

## Scope and verification

Arbitrary default expressions/calls, default classes, anonymous generic/method/
native-binding publication remain unsupported.
[Namespace defaults](cpp-namespace-exports.md) may select an imported namespace
or use `export * as default from "./module"`; they remain compiler-only qualifiers.
[Namespace imports](cpp-namespace-imports.md) can select defaults as `API.default`.
[Named generic functions](cpp-module-generics.md) can be defaults through named
declarations or declaration references; their source publication creates no native
public template API.
[Ordinary overload groups](cpp-module-overloads.md) may also be defaults. A
default named declaration belongs to its defining file's complete same-named
group; imports retain all supported candidates.
Use an existing supported declaration or plain wrapper when appropriate. Default
references select immutable module declarations; they do not run a runtime
initializer or add JavaScript live-binding behavior.

Source-file loading is required. Stdin-only publication rejects. A default is
not an implicit executable entry or native C++/C export: the existing `result`
entry convention and explicit supported entry-module function exports remain.
Default exports count toward the 256 local export clauses. A combined default
and named import list selects at most 256 bindings. Existing source graph/type/value limits
apply without a new KIR schema or runtime memory manager.

`TestCPPFrontendDefaultModuleExports` compares full results against handwritten
Go through named, anonymous-function and anonymous-arrow defaults, including
component record fields, NUL/non-ASCII strings, callbacks, private defining-file
defaults, combined/type imports and default forwarding. Separate C++/C clients,
a scalar freestanding profile and compiler success/rejection cleanup are also
checked. Koichiro gates C++ compilation; ASan/UBSan and Valgrind exercise compiler
and generated programs. See [executed verification](koichiro-compiler-verification.md)
for results and LSan availability. Host-native checks do not establish
bare-metal or cross-target execution.
