#pragma once
#include <cstdint>

namespace noise::control {
enum class Mode : std::uint8_t { Waiting = 99, Running = 100 };
}

namespace engine {
inline namespace v1 {
namespace control {
enum class Mode : std::uint16_t { Waiting = 7, Running = 42 };
using State = Mode;

inline Mode next(Mode m) noexcept(sizeof(Mode) == sizeof(std::uint16_t)) {
    return m == Mode::Waiting ? Mode::Running : Mode::Waiting;
}
inline std::int64_t add(std::int64_t left, std::int64_t right) noexcept { return left + right; }
inline std::int64_t code(std::int64_t n) noexcept { return n + 10; }
inline std::uint16_t code(std::uint16_t n) noexcept { return n + 20; }
}
}
}
