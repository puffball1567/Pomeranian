#pragma once
#include "model.hpp"

namespace facade {
using model::Mode;
inline Mode next(Mode mode) noexcept {
    return mode == Mode::Idle ? Mode::Ready : Mode::Idle;
}
}
