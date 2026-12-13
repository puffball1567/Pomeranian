#pragma once
#include "provider.hpp"

namespace enum_surface {
struct Bridge : enum_provider::Protocol {};
struct Other {
    enum class Mode : std::uint16_t { Unrelated = 6 };
};
struct Device : Bridge, Other {
    using Bridge::Mode;
};
using Handle = Device;

inline Bridge::Mode initial() noexcept { return Bridge::Mode::Idle; }
inline Handle::Mode advance(Handle::Mode mode) noexcept {
    return mode == Handle::Mode::Ready ? Handle::Mode::Running : mode;
}
}

namespace sdk = enum_surface;
