#pragma once

#include <cstdint>

namespace app {
inline namespace v1 {
enum class Mode : std::uint16_t { Idle = 5, Ready = 42, AlsoReady = Ready };
using DeviceMode = Mode;
}

enum class Offset : std::int16_t { Low = -7 };
enum class Mask : std::uint64_t { All = UINT64_MAX };
}

#ifdef POME_REWRITE_ENUM
#define Ready Idle
#endif
