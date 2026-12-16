// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"

uint64_t invertByte(uint64_t x, uint64_t y) noexcept {
  // @mem byte { free: delete, owner: flags }
  uint8_t* const flags = new uint8_t(static_cast<uint8_t>(x));
  *flags ^= static_cast<uint8_t>(y);
  const auto inverted = static_cast<uint8_t>(~*flags);
  delete flags;
  return inverted;
}

uint64_t signedMask(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  int16_t* const word = new int16_t(static_cast<int16_t>(x));
  const auto mask = static_cast<int16_t>(y);
  *word &= ~mask;
  *word |= mask & 255;
  const auto result = static_cast<uint64_t>(*word);
  delete word;
  return result;
}

uint64_t mergeFlags(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: flags }
  uint32_t* const flags = new uint32_t(static_cast<uint32_t>(x));
  const auto mask = static_cast<uint32_t>(y >> 32);
  const auto changes = static_cast<uint32_t>(y);
  *flags = (*flags & ~mask) | (changes & mask);
  const auto result = static_cast<uint64_t>(*flags);
  delete flags;
  return result;
}
