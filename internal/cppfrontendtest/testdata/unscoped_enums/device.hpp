#pragma once
#include <cstdint>
namespace device {
enum State : std::int8_t { Failed = -128, Idle = 0, Ready = 42 };
enum Port : std::uint16_t { Last = 65535 };
enum Wide : std::uint64_t { Top = UINT64_MAX };
enum class Strict : std::int8_t { Ready = 42 };
inline State readState() noexcept { return Ready; }
inline std::int32_t widen(std::int32_t value) noexcept { return value; }
}
