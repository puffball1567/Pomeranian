// @koichiro file
// @spatial file
// @initcheck file
// Handwritten C++20 reference for the race-free sharing fixture. Workers
// receive copies, a shared atomic counter, and a mutex-protected queue.
#include <array>
#include <atomic>
#include <cstdint>
#include <deque>
#include <future>
#include <iostream>
#include <memory>
#include <mutex>

struct Sample { std::int64_t base = 0; std::int32_t scale = 1; };
struct Queue { std::mutex lock; std::deque<std::int64_t> items; };

std::int64_t count(std::shared_ptr<std::atomic<std::int64_t>> counter, Sample sample, std::int32_t steps) {
  for (std::int32_t i = 0; i < steps; ++i) counter->fetch_add(sample.base + sample.scale, std::memory_order_relaxed);
  return sample.base;
}
std::int64_t sum(std::array<std::int64_t, 8> values, std::shared_ptr<Queue> results) {
  std::int64_t total = 0;
  for (auto v : values) total += v;
  std::lock_guard<std::mutex> guard(results->lock);
  results->items.push_back(total);
  return total;
}
std::int64_t round_once(std::int64_t seed) {
  auto counter = std::make_shared<std::atomic<std::int64_t>>(0);
  auto results = std::make_shared<Queue>();
  Sample sample;
  sample.base = seed;
  sample.scale = 3;
  auto a = std::async(std::launch::async, count, counter, sample, 50);
  sample.base = seed + 1;
  auto b = std::async(std::launch::async, count, counter, sample, 50);
  sample.base = -9999;
  std::array<std::int64_t, 8> values{seed, 1, 2, 3, 4, 5, 6, 7};
  auto c = std::async(std::launch::async, sum, values, results);
  values[0] = 1000000;
  auto d = std::async(std::launch::async, sum, values, results);
  const auto ra = a.get(), rb = b.get(), rc = c.get(), rd = d.get();
  const auto pair = results->items.at(0) + results->items.at(1);
  if (ra != seed || rb != seed + 1 || rc != seed + 28 || rd != 1000028) return -3;
  if (pair != seed + 1000056) return -4;
  return counter->load(std::memory_order_relaxed) + sample.base + values[0];
}
int main() {
  std::int64_t total = 0;
  for (std::int64_t seed = -16; seed < 16; ++seed) total += round_once(seed);
  std::cout << total << '\n';
}
