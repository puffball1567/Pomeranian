#pragma once
#include <cstdint>

namespace motion {
inline namespace abi {
enum class State : std::uint16_t;

inline State sample() noexcept { return static_cast<State>(7); }
}
}
