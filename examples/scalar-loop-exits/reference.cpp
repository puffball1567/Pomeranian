// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <exception>

uint64_t findStep(uint64_t x, uint64_t y) noexcept {
  // @mem current { free: delete, owner: value }
  uint64_t* const value = new uint64_t(x);
  auto n = y & 7;
  while (n != 0) {
    *value += n;
    if (n == (x & 3)) {
      const auto found = *value ^ y;
      delete value;
      return found;
    }
    --n;
  }
  const auto result = *value;
  delete value;
  return result;
}

uint64_t nestedExit(uint64_t x, uint64_t y) noexcept {
  // @mem accumulator { free: delete, owner: total }
  uint64_t* const total = new uint64_t(x);
  for (uint64_t i = 0; i < (y & 3); ++i) {
    // @mem element { free: delete, owner: item }
    uint64_t* item = nullptr;
    try {
      item = new uint64_t(y + i);
    } catch (...) {
      delete total;
      goto failed_item;
      // @goto_noreturn
      failed_item:
      (std::terminate)();
    }
    for (uint64_t j = 0; j < 3; ++j) {
      if (i + j == (x & 7)) {
        const auto result = *total ^ *item;
        delete item;
        delete total;
        return result;
      }
      *total += *item;
    }
    delete item;
  }
  const auto result = *total;
  delete total;
  return result;
}

uint64_t skipOrFinish(uint64_t x, uint64_t y) noexcept {
  // @mem initial { free: delete, owner: base }
  uint64_t* const base = new uint64_t(x);
  // @mem accumulator { free: delete, owner: acc }
  uint64_t* acc = nullptr;
  try {
    acc = new uint64_t(y);
  } catch (...) {
    delete base;
    goto failed_acc;
    // @goto_noreturn
    failed_acc:
    (std::terminate)();
  }
  for (uint64_t i = 0; i < (y & 7); ++i) {
    if (i < (x & 3)) {
      *acc += *base;
      continue;
    } else {
      delete base;
    }
    // @mem tail { free: delete, owner: last }
    uint64_t* last = nullptr;
    try {
      last = new uint64_t(i ^ *acc);
    } catch (...) {
      delete acc;
      goto failed_last;
      // @goto_noreturn
      failed_last:
      (std::terminate)();
    }
    const auto result = *last + *acc;
    delete last;
    delete acc;
    return result;
  }
  const auto result = *base ^ *acc;
  delete acc;
  delete base;
  return result;
}
