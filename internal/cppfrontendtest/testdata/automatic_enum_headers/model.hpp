#pragma once
#include <cstdint>

#ifndef POME_MODE_READY
#define POME_MODE_READY 41
#endif

namespace model {
inline namespace v1 {
enum class Mode : std::uint16_t { Idle = 5, Pending = POME_MODE_READY, Ready };
inline Mode initial() noexcept { return Mode::Idle; }
}
}
