#pragma once
// @koichiro
#include <array>
#include <cstdint>
#include <functional>
#include <utility>
namespace targs {
inline std::uint64_t live_slots = 0, created_slots = 0;
// A native user class used as a template argument.
struct Widget {
  std::int64_t scale = 3;
  std::int64_t apply(std::int64_t v) const noexcept {
    return static_cast<std::int64_t>(static_cast<std::uint64_t>(v) * static_cast<std::uint64_t>(scale));
  }
};
// Fixed-capacity storage used as a class-type template argument.
template<class T, std::uint64_t N> class Ring {
  std::array<T, N> items{};
  std::uint64_t used = 0;
public:
  bool push(T v) noexcept {
    if (used >= N) return false;
    items[used] = v;
    ++used;
    return true;
  }
  std::uint64_t size() const noexcept { return used; }
  T get(std::uint64_t i) const noexcept { return i < used ? items[i] : T{}; }
  void set(std::uint64_t i, T v) noexcept { if (i < used) items[i] = v; }
  void pop_front() noexcept {
    for (std::uint64_t i = 1; i < used; ++i) items[i - 1] = items[i];
    if (used != 0) --used;
  }
};
template<class T> class Slot {
  bool valid = true;
public:
  Slot() noexcept { ++live_slots; ++created_slots; }
  Slot(const Slot&) = delete;
  Slot& operator=(const Slot&) = delete;
  Slot(Slot&& other) noexcept : valid(other.valid) { other.valid = false; }
  Slot& operator=(Slot&& other) noexcept {
    if (this != &other) { if (valid) --live_slots; valid = other.valid; other.valid = false; }
    return *this;
  }
  ~Slot() noexcept { if (valid) --live_slots; }
};
// Keeps its elements ordered by Compare; front() is the first element.
template<class T, class Container = Ring<T, 8>, class Compare = std::less<T>> class Ordered {
  Container items;
  Compare compare;
public:
  using node_type = Slot<T>;
  using container_type = Container;
  Ordered() noexcept = default;
  Ordered(const Ordered&) = delete;
  Ordered& operator=(const Ordered&) = delete;
  Ordered(Ordered&&) noexcept = default;
  Ordered& operator=(Ordered&&) noexcept = default;
  void insert(T v) noexcept {
    if (!items.push(v)) return;
    for (std::uint64_t i = items.size() - 1; i != 0 && compare(v, items.get(i - 1)); --i) {
      items.set(i, items.get(i - 1));
      items.set(i - 1, v);
    }
  }
  T front() const noexcept { return items.get(0); }
  void pop() noexcept { items.pop_front(); }
  std::uint64_t size() const noexcept { return items.size(); }
};
template<class T, class Policy> class Scaled {
  Policy policy;
public:
  T apply(T v) const noexcept { return policy.apply(v); }
};
inline std::uint64_t live_slot_count() noexcept { return live_slots; }
inline std::uint64_t created_slot_count() noexcept { return created_slots; }
// Moving this class may throw.
inline bool throw_on_move = false;
class ThrowingMove {
  std::int64_t value = 42;
public:
  ThrowingMove() noexcept = default;
  ThrowingMove(const ThrowingMove&) = delete;
  ThrowingMove& operator=(const ThrowingMove&) = delete;
  ThrowingMove(ThrowingMove&& other) noexcept(false) : value(other.value) { if (throw_on_move) throw 1; }
  ThrowingMove& operator=(ThrowingMove&& other) noexcept(false) {
    if (throw_on_move) throw 1;
    value = other.value;
    return *this;
  }
  ~ThrowingMove() noexcept = default;
  std::int64_t read() const noexcept { return value; }
};
inline void arm_throwing_move() noexcept { throw_on_move = true; }
}
// @koichiro
// @spatial
// @initcheck
