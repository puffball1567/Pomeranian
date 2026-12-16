// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <bit>
#include <limits>
#include <numeric>
#include <utility>

uint64_t clampByte(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: sample }
  int64_t* const sample = new int64_t(static_cast<int64_t>(x - y));
  const auto v = *sample;
  const auto result = static_cast<uint8_t>(v < 0 ? 0 : (v > UINT8_MAX ? UINT8_MAX : v));
  delete sample;
  return result;
}

uint64_t checkedSigned(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: word }
  uint64_t* const word = new uint64_t(x ^ y);
  const bool ok = std::in_range<int16_t>(*word);
  const auto value = ok ? static_cast<int16_t>(*word) : int16_t{};
  delete word;
  return ok ? static_cast<uint64_t>(value) : 32768;
}

uint64_t magnitude(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: sample }
  int64_t* const sample = new int64_t(static_cast<int64_t>(x + y));
  const auto v = *sample;
  const auto result = v == INT64_MIN ? INT64_MAX : (v < 0 ? -v : v);
  delete sample;
  return static_cast<uint64_t>(result);
}

uint64_t nextPower(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: size }
  uint16_t* const size = new uint16_t(static_cast<uint16_t>((x ^ y) & 32767));
  const auto result = std::bit_ceil(*size);
  delete size;
  return result;
}

uint64_t roundedCapacity(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: size }
  uint32_t* const size = new uint32_t(static_cast<uint32_t>(x + y));
  const auto result = *size > (uint32_t{1} << 31) ? 0U : std::bit_ceil(*size);
  delete size;
  return result;
}

uint64_t alignedSize(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: size }
  uint64_t* const size = new uint64_t(x);
  const auto mask = y - 1;
  const bool ok = std::has_single_bit(y) && *size <= UINT64_MAX - mask;
  const auto result = ok ? (*size + mask) & ~mask : 0;
  delete size;
  return ok ? result : 1;
}

uint64_t signedMiddle(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: left }
  int64_t* const left = new int64_t(static_cast<int64_t>(x));
  const auto result = std::midpoint(*left, static_cast<int64_t>(y));
  delete left;
  return static_cast<uint64_t>(result);
}

uint64_t safeQuotient(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: total }
  int64_t* const total = new int64_t(static_cast<int64_t>(x));
  const auto divisor = static_cast<int64_t>(y);
  const bool ok = divisor != 0 && !(*total == INT64_MIN && divisor == -1);
  const auto result = ok ? *total / divisor : 0;
  delete total;
  return ok ? static_cast<uint64_t>(result) : 42;
}

uint64_t mixedLess(uint64_t x, uint64_t y) noexcept {
  // @mem value { free: delete, owner: sample }
  int64_t* const sample = new int64_t(static_cast<int64_t>(x));
  const bool result = std::cmp_less(*sample, y);
  delete sample;
  return result ? 1 : 0;
}
