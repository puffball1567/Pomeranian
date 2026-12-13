#pragma once
#include <cstdint>

namespace enum_overload_origin {
inline namespace v2 {
struct Protocol {
    enum class Mode : std::uint16_t { Ready = 513, Running = 2051, Paused = 1027 };
};
}

struct Device : Protocol {};
using Mode = Device::Mode;
using Snapshot = const Mode&;

inline Device::Mode initial() noexcept { return Mode::Ready; }
inline Mode step(Mode mode) noexcept {
    return mode == Mode::Ready ? Mode::Running : mode;
}
inline auto step(Snapshot mode) noexcept -> Device::Mode {
    return mode == Mode::Running ? Mode::Paused : mode;
}
inline std::uint16_t step(std::uint16_t value) noexcept { return value + 1; }

constexpr bool value_guard = false;
inline Mode guarded(Mode mode) noexcept(value_guard) { return mode; }
inline Mode guarded(Snapshot mode) noexcept { return mode; }
}

namespace enum_overload_public {
struct Device { enum class Mode : std::uint16_t { Unrelated = 3 }; };
using enum_overload_origin::initial, enum_overload_origin::step, enum_overload_origin::guarded;
}
namespace sdk = enum_overload_public;
