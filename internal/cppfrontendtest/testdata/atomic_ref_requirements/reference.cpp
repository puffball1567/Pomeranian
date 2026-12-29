// @koichiro file
// @spatial file
// @initcheck file
// Handwritten C++20 reference for the atomic_ref requirement fixture.
#include <atomic>
#include <cstdint>
#include <iostream>

static std::uint64_t mix(std::uint64_t hash, std::uint64_t value) { return hash * 1099511628211ULL + value; }

template<class T> static std::atomic_ref<T> ref(T& storage) {
  static_assert(alignof(T) >= std::atomic_ref<T>::required_alignment);
  return std::atomic_ref<T>{storage};
}

static std::uint64_t alignments() {
  std::uint64_t hash = 14695981039346656037ULL;
  hash = mix(hash, std::atomic_ref<std::int8_t>::required_alignment);
  hash = mix(hash, std::atomic_ref<std::uint8_t>::required_alignment);
  hash = mix(hash, std::atomic_ref<std::int16_t>::required_alignment);
  hash = mix(hash, std::atomic_ref<std::uint16_t>::required_alignment);
  hash = mix(hash, std::atomic_ref<std::int32_t>::required_alignment);
  hash = mix(hash, std::atomic_ref<std::uint32_t>::required_alignment);
  hash = mix(hash, std::atomic_ref<std::int64_t>::required_alignment);
  hash = mix(hash, std::atomic_ref<std::uint64_t>::required_alignment);
  hash = mix(hash, std::atomic_ref<bool>::required_alignment);
  return hash;
}
static std::int64_t scoped_storage(std::int32_t n) {
  std::int64_t total = 0;
  for (std::int32_t i = 0; i < n; ++i) {
    std::int64_t cell = i;
    ref(cell).fetch_add(10, std::memory_order_relaxed);
    if (i % 2 == 0) {
      std::uint16_t inner = static_cast<std::uint16_t>(i);
      ref(inner).fetch_xor(65535, std::memory_order_acq_rel);
      total += ref(inner).load(std::memory_order_acquire);
    }
    total += ref(cell).load(std::memory_order_acquire);
  }
  return total;
}
static std::uint8_t parameter_storage(std::uint8_t value) {
  ref(value).fetch_add(1, std::memory_order_seq_cst);
  return value;
}
static std::int8_t signed_wrap(std::int8_t value) {
  ref(value).fetch_sub(1, std::memory_order_relaxed);
  return ref(value).load(std::memory_order_relaxed);
}
static std::uint64_t exclusive(std::int32_t seed) {
  std::int32_t x = seed;
  { const std::int32_t v = x + 1; ref(x).store(v, std::memory_order_release); }
  std::int32_t old;
  { const std::int32_t v = x * 2; old = ref(x).exchange(v, std::memory_order_acq_rel); }
  std::int32_t expected = 0;
  bool failed, swapped, exchanged;
  { const std::int32_t d = x + 3; failed = ref(x).compare_exchange_strong(expected, d, std::memory_order_acq_rel, std::memory_order_acquire); }
  { const std::int32_t d = expected + 5; swapped = ref(x).compare_exchange_strong(expected, d); }
  std::int32_t observed = x;
  { const std::int32_t d = x - 1; exchanged = ref(x).compare_exchange_strong(observed, d, std::memory_order_seq_cst); }
  x = x + 1;
  bool flag = false;
  bool before;
  { const bool v = !flag; before = ref(flag).exchange(v, std::memory_order_seq_cst); }
  std::uint64_t hash = 0;
  hash = mix(hash, static_cast<std::uint64_t>(static_cast<std::int64_t>(old)));
  hash = mix(hash, failed ? 1 : 2);
  hash = mix(hash, swapped ? 3 : 4);
  hash = mix(hash, static_cast<std::uint64_t>(static_cast<std::int64_t>(expected)));
  hash = mix(hash, exchanged ? 5 : 6);
  hash = mix(hash, static_cast<std::uint64_t>(static_cast<std::int64_t>(observed)));
  hash = mix(hash, static_cast<std::uint64_t>(static_cast<std::int64_t>(x)));
  hash = mix(hash, before ? 7 : 8);
  hash = mix(hash, ref(flag).load() ? 9 : 10);
  return hash;
}
int main() {
  std::uint64_t hash = alignments();
  hash = mix(hash, static_cast<std::uint64_t>(scoped_storage(17)));
  hash = mix(hash, parameter_storage(254));
  hash = mix(hash, parameter_storage(255));
  hash = mix(hash, static_cast<std::uint64_t>(static_cast<std::int64_t>(signed_wrap(-128))));
  hash = mix(hash, static_cast<std::uint64_t>(static_cast<std::int64_t>(signed_wrap(0))));
  for (std::int32_t seed = -40; seed <= 40; seed += 8) hash = mix(hash, exclusive(seed));
  std::cout << hash << '\n';
}
