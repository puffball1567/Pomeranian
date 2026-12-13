#pragma once
#include <cstdint>

namespace decoy {
inline std::int64_t advance(std::int64_t n) noexcept { return n + 99; }
}

namespace engine {
inline namespace v1 {
enum class Mode : std::uint16_t { Waiting = 7, Running = 42 };
using State = Mode;

inline State advance(State state) noexcept(sizeof(State) == sizeof(std::uint16_t)) {
    return state == State::Waiting ? State::Running : State::Waiting;
}

inline std::int64_t sum(std::int64_t left, std::int64_t right) noexcept { return left + right; }
inline std::int64_t overload(std::int64_t n) noexcept { return n + 10; }
inline std::uint16_t overload(std::uint16_t n) noexcept { return n + 20; }
inline std::uint16_t mixed(std::uint16_t n) noexcept { return n + 30; }
inline std::uint16_t inspect(Mode mode) noexcept { return static_cast<std::uint16_t>(mode) + 1; }
inline std::uint16_t inspect(const Mode& mode) noexcept { return static_cast<std::uint16_t>(mode) + 2; }
inline State mayThrow(State state) noexcept(false) { return state; }
inline State borrow(const State& state) noexcept { return state; }
static inline State internal(State state) noexcept { return state; }
}
}
