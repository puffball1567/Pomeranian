// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <bit>

// The Clang reference uses native reversal intrinsics for C++20.
uint64_t flipWord(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint32_t* const word = new uint32_t(static_cast<uint32_t>(x ^ y));
  const auto result = __builtin_bitreverse32(*word);
  delete word;
  return result;
}

uint64_t flipWide(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint64_t* const word = new uint64_t(x + y);
  const auto result = __builtin_bitreverse64(*word);
  delete word;
  return result;
}

uint64_t swapHalf(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint16_t* const word = new uint16_t(static_cast<uint16_t>(x ^ y));
  const auto result = __builtin_bswap16(*word);
  delete word;
  return result;
}

uint64_t swapWide(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint64_t* const word = new uint64_t(x ^ y);
  const auto result = __builtin_bswap64(*word);
  delete word;
  return result;
}

uint64_t turnSample(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint16_t* const word = new uint16_t(static_cast<uint16_t>(x));
  const auto count = static_cast<int64_t>(y);
  const auto result = std::rotr(*word, static_cast<int>(count % 16));
  delete word;
  return result;
}

uint64_t turnMask(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint64_t* const word = new uint64_t(x);
  const auto result = std::rotl(*word, static_cast<int>(y % 64)) ^ std::bit_floor(y);
  delete word;
  return result;
}
