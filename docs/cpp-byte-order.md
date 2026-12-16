# Explicit integer byte order

Four operations encode or decode fixed-width integers independently of
host byte order.

```ts
function result(): int64_t {
  const bytes = toBytesBE(uint32_t(0x12345678));
  const value = fromBytesBE<uint32_t>(bytes);
  return value as int64_t;
}
```

`toBytesLE(value)` and `toBytesBE(value)` produce a fixed `uint8_t` array whose length
is the integer width divided by eight. `fromBytesLE<Integer>(bytes)` and
`fromBytesBE<Integer>(bytes)` require exactly that number of `uint8_t` elements.
Both signed and unsigned 8/16/32/64-bit integers are supported. Signed values use
their two's-complement bit representation, including minimum values. Boolean,
records, pointers, dynamic buffers and wrong-sized or non-uint8 arrays are
rejected. Decoding does not truncate, extend or consume a prefix implicitly.

LE stores the least-significant byte first and BE stores it last. For the example,
BE is `[0x12, 0x34, 0x56, 0x78]` and LE is its reverse. Decode and encode may be
composed in either order, including deliberate byte reversal by mixing orders.
Each operand is evaluated once. Arrays are independent value copies. No pointer
cast, raw allocation, alias or user-managed release is introduced.

On a uniformly little- or big-endian target with a trivially copyable
byte array of the expected size, generated C++ uses `std::bit_cast` and
reverses the bytes when the requested order differs from native order.
Other layouts use bounded unsigned shifts. The
[C++20 comparison](verification/scalar-bytes.md) covers both implementations.

Callers choose field order, framing, validation and buffer layout.
The byte operations preserve native C++ record layout and hide padding.

All four operations also support [module constant evaluation](cpp-byte-constants.md)
and pure array-builder bounds, with the same exact-width and byte-order rules.
