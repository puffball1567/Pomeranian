#pragma once

#include <cstdint>

namespace native_fixture {
enum class Mode : std::uint16_t { Idle = 5, Ready = 42 };
enum class Other : std::uint16_t { Ready = 42 };
}
