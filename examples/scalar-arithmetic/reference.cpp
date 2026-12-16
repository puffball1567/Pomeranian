// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"

uint64_t narrowProduct(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint16_t* const word = new uint16_t(static_cast<uint16_t>(x));
  *word = static_cast<uint16_t>(static_cast<uint32_t>(*word) * static_cast<uint16_t>(y));
  const uint64_t product = *word;
  delete word;
  return product;
}

uint64_t signedDelta(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: offset }
  int8_t* const offset = new int8_t(static_cast<int8_t>(x));
  *offset = static_cast<int8_t>(*offset - static_cast<int8_t>(y));
  const int32_t delta = *offset;
  delete offset;
  return static_cast<uint64_t>(delta + 128);
}

uint64_t reverseBalance(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: balance }
  int64_t* const balance = new int64_t(static_cast<int64_t>(x));
  *balance = static_cast<int64_t>(static_cast<uint64_t>(*balance) + y);
  const auto result = static_cast<int64_t>(0ULL - static_cast<uint64_t>(*balance));
  delete balance;
  return static_cast<uint64_t>(result);
}

uint64_t accumulateWords(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: acc }
  uint32_t* const acc = new uint32_t(static_cast<uint32_t>(x));
  for (uint64_t i = 0; i < 4; ++i) {
    const auto word = static_cast<uint16_t>(y >> (i * 16));
    *acc = *acc * 257U + word;
  }
  const uint64_t result = *acc;
  delete acc;
  return result;
}
