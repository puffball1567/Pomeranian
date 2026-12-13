#pragma once
#include "types.hpp"

namespace surface {
namespace origin = ::engine;
inline namespace v2 {
using origin::Current;
using origin::Historical;
using origin::StatePointer;
using origin::ConstState;
using origin::LegacyAlias;
}
}

namespace service {
using surface::Current;
using surface::Historical;
using surface::StatePointer;
using surface::ConstState;
using surface::LegacyAlias;

inline Current advance(Historical value) noexcept {
    return value == Historical::Waiting ? Current::Running : Current::Waiting;
}
}
