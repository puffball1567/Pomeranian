#pragma once
#include "opaque.hpp"

#ifndef POME_RUNNING_VALUE
#define POME_RUNNING_VALUE 42
#endif

namespace motion {
inline namespace abi {
enum class State : std::uint16_t;
enum class State : std::uint16_t { Ready = 7, Running = POME_RUNNING_VALUE };
}
}

namespace playback {
using motion::State;
inline State advance(State state) noexcept {
    return state == State::Ready ? State::Running : State::Ready;
}
}
