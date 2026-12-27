# Byte conversion methods and standard functions

Owning byte conversion is available through direct methods and `std/text`:

```ts
import { toBytes, fromBytes } from "std/text"

function roundTrip(values: Array<string>): Array<string> {
  return map(map(values, toBytes), fromBytes)
}

function result(): int64 {
  const original = "Hello\0🐱"
  const bytes = original.toBytes()
  let changed = bytes
  changed = arrayWrite(changed, 0, uint8(42)).value
  if (bytes.toByteString() != original) { return -1 }
  return int64(arrayRead(changed, 0).value)
}
```

The [runnable example](../examples/byte-api.kirsrc) also maps the imported
functions over empty and nonempty strings and returns 42.

| Surface | Input | Result |
| --- | --- | --- |
| `text.toBytes()` | `string` receiver | Independent `Array<uint8>` |
| `bytes.toByteString()` | `[N]uint8` or `Array<uint8>` receiver | Independent `string` |
| `toBytes(text)` from `std/text` | `string` | Independent `Array<uint8>` |
| `fromBytes(bytes)` from `std/text` | `Array<uint8>` | Independent `string` |

These use the [existing byte conversion contract](cpp-dynamic-bytes.md).
All bytes are preserved, including NUL and invalid UTF-8; `toByteString` is not
a Unicode decoder. No implicit integer narrowing or JavaScript array/string
coercion is added. Empty typed byte arrays produce empty strings. Fixed arrays
use the intrinsic `stringFromBytes` or the `toByteString` method; the standard
`fromBytes` function has an ordinary concrete dynamic-array signature.
Explicit fixed-length output remains `stringToBytes<N>(text)`.

## Function values and lookup

The standard exports are ordinary checked source functions. They support
named/namespace imports, aliases and reexports, typed function values, callbacks,
record function fields and existing immutable callable captures. They can be
stored or passed without introducing an escaping byte view or a new closure
representation. Standard-module loading remains shared across import diamonds.

Builtin methods support direct calls, chains and literal selectors such as
`text["toBytes"]()` and `bytes["toByteString"]()`. Saving a builtin method,
optional builtin invocation, runtime property names and explicit builtin type
arguments remain unsupported. Use the standard functions or a normal source
wrapper where a function value is needed.

Declared source extensions and record function fields retain lookup priority.
A visible extension with the same name keeps ordinary receiver/type/shadow
checks; a mismatched extension does not silently fall back to the builtin.
Ordinary free functions or local variables with those names do not replace a
builtin property on strings or arrays.

## Storage and implementation

The receiver executes once, including when a result is discarded. Inputs and
outputs retain independent storage and automatic value/RAII cleanup. Ordinary
source wrappers retain their existing call/copy costs. There is no zero-copy,
bounded-allocation or runtime-speed claim.

Method normalization reuses existing checked KIR byte-conversion operations.
The standard wrappers share `source_stdlib_text.cpp` with the other text
functions. The compiler and CMake inventories compile that file once.
The accompanying hexadecimal output helper now appends reserved output by
range traversal so full-file bounds checking requires no result-field indexing.
Its strict validation and byte results are preserved. There is no KIR schema,
allocator policy or native public buffer ABI change. Allocating module constants and strict freestanding usage remain
rejected, even for empty values.

See the [verification report](verification/byte-api.md) for byte-exact Go
comparisons, lookup/evaluation checks and compiler/runtime memory results.
