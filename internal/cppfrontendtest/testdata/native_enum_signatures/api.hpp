#pragma once
#include <cstdint>

namespace enum_origin {
inline namespace v2 {
struct Protocol {
    enum class Mode : std::uint16_t { Waiting = 5, Ready = 513, Running = 2051 };
};
}

struct View : Protocol {};
using State = View::Mode;
using Snapshot = const State&;

inline View::Mode initial() noexcept { return View::Mode::Ready; }
inline State next(View::Mode mode) noexcept {
    return mode == View::Mode::Ready ? View::Mode::Running : mode;
}
inline auto observe(Snapshot mode) noexcept -> View::Mode { return mode; }
}

namespace enum_public {
struct View {
    enum class Mode : std::uint16_t { Waiting = 9 };
};
using enum_origin::initial, enum_origin::next, enum_origin::observe;
}

namespace sdk = enum_public;
