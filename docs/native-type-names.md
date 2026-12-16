# C and C++ scalar names

Pomeranian v0.3.0 accepts native scalar names in
Pomeranian type positions. Use the same name as the C or C++ interface when
it helps readers compare a declaration with a header. The earlier type
spellings remain available.

```ts
type Sample = int16_t;

function normalize(input: Sample, enabled: bool): double {
    return enabled ? (input as double) / 32768.0 : 0.0;
}

function result(): int64_t {
    const samples: Sample[2] = [0, 16384];
    return normalize(samples[1], true) == 0.5 ? 42 : 0;
}
```

## Spelling and representation

Each row resolves to one KIR type. Mixing the two spellings adds no
conversion, allocation or runtime type test. Existing arithmetic, range
checks and API restrictions still apply.

| Native spelling | Earlier spelling | KIR | Generated C++ |
| --- | --- | --- | --- |
| `bool` | `boolean` | `bool` | `bool` |
| `float` | `float32` | `f32` | `float` |
| `double` | `float64` | `f64` | `double` |
| `int8_t` | `int8` | `i8` | `std::int8_t` |
| `int16_t` | `int16` | `i16` | `std::int16_t` |
| `int32_t` | `int32` | `i32` | `std::int32_t` |
| `int64_t` | `int64` | `i64` | `std::int64_t` |
| `uint8_t` | `uint8` | `u8` | `std::uint8_t` |
| `uint16_t` | `uint16` | `u16` | `std::uint16_t` |
| `uint32_t` | `uint32` | `u32` | `std::uint32_t` |
| `uint64_t` | `uint64` | `u64` | `std::uint64_t` |

## Conversions and migration

The new names apply to parameters, results, variable declarations, type
aliases, generic arguments and fixed arrays. They are reserved just like the
earlier spellings. Rename any function, local binding, parameter, type alias
or import alias that used one of these names. For example, rename a function
that multiplies by two from `double` to `twice`, including references to it.

```ts
function twice(x: int32_t): int32_t { return x * 2; }

function result(): int64_t {
    const value: int32_t = 21;
    const a = double(value);
    const b = value as double;
    return a == b ? int64_t(twice(value)) : 0;
}
```

Both numeric conversion forms emit identical KIR. In this example `a`
and `b` are both 21.0. The call to `twice` produces 42. Neither form permits
unchecked floating-point to integer conversions. Use `tryInteger<T>` for
that case. The existing boolean rules still apply. `bool` is a type name
and does not introduce numeric truthiness conversions.

## Native boundaries

Keep the Pomeranian declaration form `const value: T = expression` and
the suffix form `T[N]` for fixed arrays. A fixed array lowers to
`std::array`. Passing it as a C pointer and length requires an appropriate
[buffer contract](cpp-c-linkage.md). Likewise `Array<T>` and `string`
retain their own value semantics even when their storage uses
`std::vector` and `std::string`.

The frontend does not interpret arbitrary C++ declarators or `std::`
paths in source annotations. Native class and enum identities use
[explicit header and symbol bindings](cpp-native-type-modules.md).
For a C function, use the [C linkage contract](cpp-c-linkage.md) with
`import cpp`. Adding a scalar spelling does not authorize a new C ABI
signature or change what Koichiro verifies inside an external library.

### Target-dependent types

With an explicit data model the frontend has width-based aliases
`c_int`, `c_uint`, `c_long` and `c_ulong`. With an explicit pointer width
it also has `isize`, `usize` and `uintptr`. These aliases describe widths.
Two native C++ types can have the same size and select different overloads.
For example, an LLP64 target can have distinct 32-bit `int` and `long`.

Future bindings for `int`, `long`, `char` and `size_t` must preserve the
target compiler's actual type through overload selection, template arguments
and C ABI checks. Do not infer native type identity from the host width.

See the [verification record](verification/native-type-names.md) for
conversion, alias and native execution checks.
