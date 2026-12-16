// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"

// Encode the overflow flag one bit above the wrapped payload.
uint64_t addByte(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new int8_t(static_cast<int8_t>(x));
  int8_t sum{};
  const bool overflow = __builtin_add_overflow(*a, static_cast<int8_t>(y), &sum);
  delete a;
  return static_cast<uint8_t>(sum) + (overflow ? 256U : 0U);
}

uint64_t subtractHalf(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new uint16_t(static_cast<uint16_t>(x));
  uint16_t difference{};
  const bool overflow = __builtin_sub_overflow(*a, static_cast<uint16_t>(y), &difference);
  delete a;
  return difference + (overflow ? 65536U : 0U);
}

uint64_t multiplyWord(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new int32_t(static_cast<int32_t>(x));
  int32_t product{};
  const bool overflow = __builtin_mul_overflow(*a, static_cast<int32_t>(y), &product);
  delete a;
  return static_cast<uint32_t>(product) + (overflow ? (uint64_t{1} << 32) : 0);
}

uint64_t allocationSize(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: count }
  auto* const count = new uint64_t(x);
  uint64_t bytes{}, total{};
  const bool productOverflow = __builtin_mul_overflow(*count, y, &bytes);
  const bool sumOverflow = __builtin_add_overflow(bytes, uint64_t{64}, &total);
  delete count;
  return productOverflow || sumOverflow ? 0 : total;
}

uint64_t addLimit(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new uint64_t(x);
  uint64_t sum{};
  if (__builtin_add_overflow(*a, y, &sum)) sum = UINT64_MAX;
  delete a;
  return sum;
}

uint64_t subtractLimit(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new uint64_t(x);
  uint64_t difference{};
  if (__builtin_sub_overflow(*a, y, &difference)) difference = 0;
  delete a;
  return difference;
}

uint64_t multiplyLimit(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new uint64_t(x);
  uint64_t product{};
  if (__builtin_mul_overflow(*a, y, &product)) product = UINT64_MAX;
  delete a;
  return product;
}

uint64_t signedAddLimit(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new int64_t(static_cast<int64_t>(x));
  int64_t sum{};
  if (__builtin_add_overflow(*a, static_cast<int64_t>(y), &sum))
    sum = *a < 0 ? INT64_MIN : INT64_MAX;
  delete a;
  return static_cast<uint64_t>(sum);
}

uint64_t signedSubtractLimit(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new int64_t(static_cast<int64_t>(x));
  int64_t difference{};
  if (__builtin_sub_overflow(*a, static_cast<int64_t>(y), &difference))
    difference = *a < 0 ? INT64_MIN : INT64_MAX;
  delete a;
  return static_cast<uint64_t>(difference);
}

uint64_t signedMultiplyLimit(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: a }
  auto* const a = new int64_t(static_cast<int64_t>(x));
  const auto b = static_cast<int64_t>(y);
  int64_t product{};
  if (__builtin_mul_overflow(*a, b, &product))
    product = (*a < 0) != (b < 0) ? INT64_MIN : INT64_MAX;
  delete a;
  return static_cast<uint64_t>(product);
}
