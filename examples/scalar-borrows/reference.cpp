// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <array>
#include <memory>
#include <new>
#include <utility>
#include <vector>

using Counter = std::unique_ptr<uint64_t>;

static Counter counter(uint64_t value) noexcept {
  Counter result(new (std::nothrow) uint64_t(value));
  if (!result) __builtin_trap();
  return result;
}

static std::vector<Counter> counters(uint64_t x, uint64_t y) noexcept {
  auto first = counter(x);
  auto second = counter(y);
  std::vector<Counter> result;
  result.reserve(2);
  result.push_back(std::move(first));
  result.push_back(std::move(second));
  return result;
}

uint64_t addBox(uint64_t x, uint64_t y) noexcept {
  auto total = counter(x);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y);
  *total += *word;
  delete word;
  return *total;
}

uint64_t updateCounter(uint64_t x, uint64_t y) noexcept {
  struct Item { Counter count; uint64_t mask; };
  Item item{counter(x), y};
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y);
  *item.count ^= *word;
  item.mask = *word + x;
  delete word;
  return *item.count + item.mask;
}

uint64_t copySibling(uint64_t x, uint64_t y) noexcept {
  struct Packet { Counter key; std::array<uint64_t, 2> tags; };
  Packet packet{counter(y), {x, y}};
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  const auto tags = packet.tags;
  packet.tags[0] += *word;
  *word = tags[0] ^ *packet.key;
  const auto saved = *word;
  delete word;
  return saved + packet.tags[0];
}

uint64_t countSamples(uint64_t x, uint64_t y) noexcept {
  const std::vector<uint64_t> samples{x, y};
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x);
  *word += samples.size();
  const auto saved = *word;
  delete word;
  return saved;
}

uint64_t readSample(uint64_t x, uint64_t y) noexcept {
  const std::vector<uint64_t> samples{x, y};
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y & 3);
  const auto sample = *word < samples.size() ? samples[*word] : x ^ y;
  delete word;
  return sample;
}

uint64_t readSigned(uint64_t x, uint64_t y) noexcept {
  const std::vector<uint64_t> samples{x, y};
  // @mem value { free: delete, owner: word }
  auto* const word = new int64_t(static_cast<int64_t>(x));
  const auto index = static_cast<uint64_t>(*word);
  const auto sample = *word >= 0 && index < samples.size() ? samples[index] : y + 1;
  delete word;
  return sample;
}

uint64_t readField(uint64_t x, uint64_t y) noexcept {
  struct Page { uint64_t seed; std::vector<uint64_t> values; };
  Page page{x, {x, y}};
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x & 1);
  if (*word < page.values.size()) page.seed += page.values[*word];
  delete word;
  return page.seed;
}

uint64_t readBoxed(uint64_t x, uint64_t y) noexcept {
  const auto values = counters(x, y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y);
  const auto sample = *word < values.size() ? *values[*word].get() : x + y;
  delete word;
  return sample;
}

uint64_t writeBoxed(uint64_t x, uint64_t y) noexcept {
  auto values = counters(x, y);
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x + y);
  const auto index = x & 3;
  const bool ok = index < values.size();
  if (ok) *values[index].get() = *word;
  delete word;
  if (!ok) return *values[0].get() + *values[1].get();
  return *values[0].get() ^ *values[1].get();
}

uint64_t writeField(uint64_t x, uint64_t y) noexcept {
  struct Page { std::vector<Counter> values; };
  Page page{counters(x, y)};
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(x ^ y);
  const auto index = y & 1;
  const bool ok = index < page.values.size();
  if (ok) *page.values[index].get() = *word;
  const auto entry = *page.values[0].get();
  delete word;
  return ok ? entry : y;
}

uint64_t sampleOr(uint64_t x, uint64_t y) noexcept {
  const std::vector<uint64_t> samples{x, y};
  // @mem value { free: delete, owner: word }
  auto* const word = new uint64_t(y & 3);
  const auto fallback = x ^ y;
  const auto value = *word < samples.size() ? samples[*word] : fallback;
  delete word;
  return value;
}

uint64_t relativeSample(uint64_t x, uint64_t y) noexcept {
  const std::vector<uint64_t> samples{x, y};
  // @mem value { free: delete, owner: word }
  auto* const word = new int64_t(static_cast<int64_t>(x));
  const auto size = static_cast<int64_t>(samples.size());
  const auto index = *word < 0 ? *word + size : *word;
  const auto fallback = y + 1;
  const auto value = index >= 0 && index < size ? samples[static_cast<std::size_t>(index)] : fallback;
  delete word;
  return value;
}

uint64_t relativeBoxed(uint64_t x, uint64_t y) noexcept {
  const auto values = counters(x, y);
  // @mem value { free: delete, owner: word }
  auto* const word = new int64_t(static_cast<int64_t>(y));
  const auto size = static_cast<int64_t>(values.size());
  const auto index = *word < 0 ? *word + size : *word;
  const auto value = index >= 0 && index < size ? *values[static_cast<std::size_t>(index)].get() : x ^ y;
  delete word;
  return value;
}
