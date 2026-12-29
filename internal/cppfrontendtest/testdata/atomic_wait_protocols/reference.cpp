// @koichiro file
// @spatial file
// @initcheck file
// Handwritten C++20 reference for the atomic wait protocol fixture.
#include <atomic>
#include <cstdint>
#include <future>
#include <iostream>
#include <memory>

template<class T> using Shared = std::shared_ptr<std::atomic<T>>;

std::int64_t pong(Shared<std::int64_t> counter, std::int64_t rounds) {
  for (std::int64_t k = 0; k < rounds; ++k) {
    counter->wait(2 * k, std::memory_order_acquire);
    if (counter->load(std::memory_order_relaxed) != 2 * k + 1) return -2;
    counter->store(2 * k + 2, std::memory_order_release);
    counter->notify_one();
  }
  return rounds;
}
int ping_pong(std::int64_t rounds) {
  auto counter = std::make_shared<std::atomic<std::int64_t>>(0);
  auto partner = std::async(std::launch::async, pong, counter, rounds);
  for (std::int64_t k = 0; k < rounds; ++k) {
    counter->store(2 * k + 1, std::memory_order_release);
    counter->notify_one();
    counter->wait(2 * k + 1, std::memory_order_acquire);
    if (counter->load(std::memory_order_relaxed) != 2 * k + 2) return -4;
  }
  return partner.get() == rounds ? 1 : -5;
}
std::int64_t arrive(Shared<std::int32_t> arrivals, Shared<std::int64_t> gate) {
  arrivals->fetch_add(1, std::memory_order_acq_rel);
  arrivals->notify_one();
  gate->wait(0, std::memory_order_acquire);
  return gate->load(std::memory_order_relaxed);
}
int gate(std::int64_t value) {
  auto arrivals = std::make_shared<std::atomic<std::int32_t>>(0);
  auto open = std::make_shared<std::atomic<std::int64_t>>(0);
  auto a = std::async(std::launch::async, arrive, arrivals, open);
  auto b = std::async(std::launch::async, arrive, arrivals, open);
  auto c = std::async(std::launch::async, arrive, arrivals, open);
  for (;;) {
    const auto current = arrivals->load(std::memory_order_acquire);
    if (current == 3) break;
    arrivals->wait(current, std::memory_order_acquire);
  }
  open->store(value, std::memory_order_release);
  open->notify_all();
  const auto ra = a.get(), rb = b.get(), rc = c.get();
  return ra == value && rb == value && rc == value ? 1 : -3;
}
int boundaries() {
  std::atomic<bool> ready{true};
  ready.wait(false, std::memory_order_seq_cst);
  ready.notify_one();
  ready.notify_all();
  std::atomic<std::uint64_t> wide{18446744073709551615ULL};
  wide.wait(0, std::memory_order_relaxed);
  return 1;
}
int main() {
  std::int64_t total = 0;
  for (std::int64_t round = 1; round <= 24; ++round) {
    const int parts = ping_pong(round) + gate(round * 11) + boundaries();
    if (parts != 3) { std::cout << -round << '\n'; return 0; }
    total += round;
  }
  std::cout << total << '\n';
}
