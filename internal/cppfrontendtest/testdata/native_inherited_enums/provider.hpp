#pragma once
#include <cstdint>

namespace enum_provider {
inline namespace v2 {
struct Protocol {
    enum class Mode : std::uint16_t { Idle = 3, Ready = 513, Running = 2049 };
};
}
}
