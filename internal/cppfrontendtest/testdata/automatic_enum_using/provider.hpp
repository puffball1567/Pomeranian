#pragma once
#include <cstdint>

namespace model {
inline namespace v1 {
enum class Mode : std::uint16_t { Idle = 5, Ready = 42 };
enum Legacy : std::uint16_t { LegacyReady = 42 };
}
}
