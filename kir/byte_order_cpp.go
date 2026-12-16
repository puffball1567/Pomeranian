package kir

// A native bit cast requires uniform host byte order and a padding-free
// byte array. The range loops also work on targets with mixed endianness.
const cppByteOrderPrelude = `
template <typename T>
inline constexpr bool kir_native_bytes =
    (std::endian::native == std::endian::big || std::endian::native == std::endian::little)
    && sizeof(std::array<std::uint8_t, sizeof(T)>) == sizeof(T)
    && std::is_trivially_copyable_v<std::array<std::uint8_t, sizeof(T)>>;

template <typename T, bool Big>
static constexpr T kir_wire_word(T value) noexcept {
  if constexpr (Big == (std::endian::native == std::endian::big)) return value;
  using U = std::make_unsigned_t<T>;
  return static_cast<T>(kir_reverse_word<U, false>(static_cast<U>(value)));
}

template <typename T, bool Big>
static constexpr std::array<std::uint8_t, sizeof(T)> kir_encode_bytes(T value) noexcept {
  std::array<std::uint8_t, sizeof(T)> bytes{};
  if constexpr (kir_native_bytes<T>) {
    return std::bit_cast<decltype(bytes)>(kir_wire_word<T, Big>(value));
  }
  const auto word = static_cast<std::uint64_t>(value);
  std::size_t i = 0;
  for (auto& byte : bytes) {
    const auto shift = (Big ? sizeof(T) - 1 - i : i) * 8;
    byte = static_cast<std::uint8_t>(word >> shift);
    ++i;
  }
  return bytes;
}

template <typename T, bool Big>
static constexpr T kir_decode_bytes(const std::array<std::uint8_t, sizeof(T)>& bytes) noexcept {
  if constexpr (kir_native_bytes<T>) {
    return kir_wire_word<T, Big>(std::bit_cast<T>(bytes));
  }
  std::uint64_t word = 0;
  std::size_t i = 0;
  for (auto& byte : bytes) {
    const auto shift = (Big ? sizeof(T) - 1 - i : i) * 8;
    word |= static_cast<std::uint64_t>(byte) << shift;
    ++i;
  }
  return static_cast<T>(word);
}
`
