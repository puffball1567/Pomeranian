#pragma once
#include "provider.hpp"

namespace facade {
namespace model {
enum class Mode : std::uint16_t { Ready = 99 };
}
namespace origin = ::model;
inline namespace api {
using origin::Mode;
using origin::Legacy;
}
}

namespace service {
using facade::Mode;
using facade::Legacy;
inline Mode next(Mode mode) noexcept {
    return mode == Mode::Idle ? Mode::Ready : Mode::Idle;
}
}
