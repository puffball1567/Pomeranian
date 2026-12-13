#pragma once
#include <cstdint>

namespace model {
inline namespace v1 {
enum class Mode : std::uint16_t { Idle = 5, Pending = 41, Ready };
}
}
