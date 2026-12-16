// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <array>
#include <bit>

static_assert(std::endian::native == std::endian::little ||
              std::endian::native == std::endian::big);

template <std::endian Order, class T>
static T wire(T value) noexcept {
  if constexpr (Order == std::endian::native) return value;
  if constexpr (sizeof(T) == 2) return static_cast<T>(__builtin_bswap16(value));
  if constexpr (sizeof(T) == 4) return static_cast<T>(__builtin_bswap32(value));
  return static_cast<T>(__builtin_bswap64(value));
}

template <std::endian Order, class T>
static auto encode(T value) noexcept {
  return std::bit_cast<std::array<uint8_t, sizeof(T)>>(wire<Order>(value));
}

template <class T, std::endian Order>
static T decode(const std::array<uint8_t, sizeof(T)>& bytes) noexcept {
  return wire<Order>(std::bit_cast<T>(bytes));
}

uint64_t networkTag(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint32_t(static_cast<uint32_t>(x ^ y));
  const auto bytes = encode<std::endian::big>(*word);
  delete word;
  return bytes[0];
}

uint64_t signedField(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new int16_t(static_cast<int16_t>(x + y));
  const auto bytes = encode<std::endian::little>(*word);
  const auto value = decode<int16_t, std::endian::big>(bytes);
  delete word;
  return static_cast<uint64_t>(value);
}

uint64_t swappedWord(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint32_t(static_cast<uint32_t>(x - y));
  const auto bytes = encode<std::endian::big>(*word);
  delete word;
  return decode<uint32_t, std::endian::little>(bytes);
}

uint64_t swappedWide(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x ^ y);
  const auto value = decode<uint64_t, std::endian::big>(encode<std::endian::little>(*word));
  delete word;
  return value;
}

uint64_t replaceTag(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint32_t(static_cast<uint32_t>(x));
  auto bytes = encode<std::endian::big>(*word);
  bytes[0] = static_cast<uint8_t>(y);
  delete word;
  return decode<uint32_t, std::endian::big>(bytes);
}

uint64_t adjustByte(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  auto bytes = encode<std::endian::little>(*word);
  bytes[2] += static_cast<uint8_t>(y);
  delete word;
  return decode<uint64_t, std::endian::little>(bytes);
}

uint64_t byteAt(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  const auto bytes = encode<std::endian::big>(*word);
  const auto index = y & 7;
  const auto result = bytes[index];
  delete word;
  return result;
}

uint64_t copyBytes(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint32_t(static_cast<uint32_t>(x));
  const auto original = encode<std::endian::little>(*word);
  auto copy = original;
  copy[1] ^= static_cast<uint8_t>(y);
  delete word;
  return static_cast<uint64_t>(decode<uint32_t, std::endian::little>(copy)) + original[1];
}

uint64_t twoWords(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint32_t(static_cast<uint32_t>(x));
  std::array<uint32_t, 2> parts{*word, static_cast<uint32_t>(y)};
  parts[0] += parts[1];
  delete word;
  return parts[0];
}

uint64_t firstByte(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x + y);
  const auto result = encode<std::endian::big>(*word)[0];
  delete word;
  return result;
}
