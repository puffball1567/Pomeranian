// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <exception>

static void increment(uint64_t& value, uint64_t delta) noexcept {
  value += delta;
}

uint64_t releasePair(uint64_t x, uint64_t y) noexcept {
  // @mem left { free: delete, owner: first }
  uint64_t* const first = new uint64_t(x);
  // @mem right { free: delete, owner: second }
  uint64_t* second = nullptr;
  try {
    second = new uint64_t(*first + y);
  } catch (...) {
    delete first;
    goto failed_second;
    // @goto_noreturn
    failed_second:
    (std::terminate)();
  }
  auto result = *first;
  if (x < y) {
    delete first;
    increment(*second, y);
    result ^= *second;
    delete second;
  } else {
    result ^= *second;
    delete second;
    increment(*first, y);
    result += *first;
    delete first;
  }
  return result;
}

uint64_t releaseEarly(uint64_t x, uint64_t y) noexcept {
  // @mem left { free: delete, owner: first }
  uint64_t* const first = new uint64_t(x);
  // @mem right { free: delete, owner: second }
  uint64_t* second = nullptr;
  try {
    second = new uint64_t(y);
  } catch (...) {
    delete first;
    goto failed_second;
    // @goto_noreturn
    failed_second:
    (std::terminate)();
  }
  if (*first == *second) {
    const auto result = *first + *second;
    delete second;
    delete first;
    return result;
  }
  {
    // @mem difference { free: delete, owner: delta }
    uint64_t* delta = nullptr;
    try {
      delta = new uint64_t(*first ^ *second);
    } catch (...) {
      delete second;
      delete first;
      goto failed_delta;
      // @goto_noreturn
      failed_delta:
      (std::terminate)();
    }
    delete first;
    increment(*second, *delta);
    delete delta;
  }
  const auto result = *second;
  delete second;
  return result;
}

uint64_t releasePartial(uint64_t x, uint64_t y) noexcept {
  // @mem left { free: delete, owner: first }
  uint64_t* const first = new uint64_t(x);
  // @mem right { free: delete, owner: second }
  uint64_t* second = nullptr;
  try {
    second = new uint64_t(y);
  } catch (...) {
    delete first;
    goto failed_second;
    // @goto_noreturn
    failed_second:
    (std::terminate)();
  }
  if (*first > *second) {
    *second += *first;
    delete first;
  } else {
    *second ^= *first;
    delete first;
  }
  const auto result = *second;
  delete second;
  return result;
}

uint64_t loopBorrow(uint64_t x, uint64_t y) noexcept {
  // @mem remaining { free: delete, owner: count }
  uint64_t* const count = new uint64_t(y & 7);
  auto value = x;
  while (*count != 0) {
    --*count;
    if (*count == 4) { continue; }
    value ^= *count;
    increment(value, y);
    if (*count == 2) { break; }
  }
  const auto result = value + *count;
  delete count;
  return result;
}

uint64_t loopLocal(uint64_t x, uint64_t y) noexcept {
  // @mem accumulator { free: delete, owner: total }
  uint64_t* const total = new uint64_t(x);
  const auto limit = y & 7;
  for (uint64_t i = 0; i < limit; ++i) {
    // @mem element { free: delete, owner: item }
    uint64_t* item = nullptr;
    try {
      item = new uint64_t(*total ^ i);
    } catch (...) {
      delete total;
      goto failed_item;
      // @goto_noreturn
      failed_item:
      (std::terminate)();
    }
    if (i == 1) {
      delete item;
      continue;
    }
    increment(*total, *item);
    delete item;
    if (i == 4) { break; }
  }
  const auto result = *total;
  delete total;
  return result;
}

uint64_t loopNested(uint64_t x, uint64_t y) noexcept {
  auto result = x;
  for (uint64_t i = 0; i < (x & 3); ++i) {
    // @mem delta { free: delete, owner: step }
    uint64_t* const step = new uint64_t(y + i);
    for (uint64_t j = 0; j < (y & 3); ++j) {
      if (j == 1) { continue; }
      *step += result;
    }
    result ^= *step;
    delete step;
  }
  return result;
}

uint64_t loopPost(uint64_t x, uint64_t y) noexcept {
  // @mem index { free: delete, owner: cursor }
  uint64_t* const cursor = new uint64_t(0);
  auto sum = x;
  for (; *cursor < (y & 7); ++*cursor) {
    if (*cursor == 2) { continue; }
    sum += *cursor;
  }
  const auto result = sum ^ *cursor;
  delete cursor;
  return result;
}
