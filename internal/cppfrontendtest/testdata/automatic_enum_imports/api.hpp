#pragma once

#include <cstdint>

namespace app {
inline namespace v1 {
enum class Mode : std::uint16_t { Idle = 5, Ready = 42 };
using PublicMode = Mode;

inline Mode advance(Mode mode) noexcept {
  return mode == Mode::Idle ? Mode::Ready : mode;
}

inline Mode borrow(const Mode& mode) noexcept {
  return mode;
}
}

enum class Other : std::uint16_t { Ready = 42 };
enum class Character : char { Ready = 'x' };
enum Inferred { First = 0 };
enum OldMode : std::uint16_t { Older = 0 };
}
