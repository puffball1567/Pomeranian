// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"

uint64_t packByte(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: byte }
  uint8_t* const byte = new uint8_t(static_cast<uint8_t>(x));
  *byte = static_cast<uint8_t>((*byte << 3) | (y & 7));
  const uint64_t packed = *byte;
  delete byte;
  return packed;
}

uint64_t signedShift(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: sample }
  int16_t* const sample = new int16_t(static_cast<int16_t>(x));
  const auto scaled = static_cast<int16_t>(*sample >> (y & 15));
  delete sample;
  return static_cast<uint64_t>(scaled);
}

uint64_t windowBits(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint32_t* const word = new uint32_t(static_cast<uint32_t>(x));
  const uint32_t bits = (*word >> (y % 29)) & 15U;
  delete word;
  return bits;
}

uint64_t signedBuckets(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: sample }
  int64_t* const sample = new int64_t(static_cast<int64_t>(x ^ y));
  const auto quotient = *sample / 7;
  const auto remainder = *sample % 7;
  delete sample;
  return static_cast<uint64_t>(quotient) ^ static_cast<uint64_t>(remainder);
}

uint64_t oddQuotient(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: total }
  uint64_t* const total = new uint64_t(x);
  const auto quotient = *total / (y | 1);
  delete total;
  return quotient;
}

uint64_t oddRemainder(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: total }
  uint32_t* const total = new uint32_t(static_cast<uint32_t>(x));
  const auto remainder = *total % (1U | static_cast<uint32_t>(y));
  delete total;
  return remainder;
}
