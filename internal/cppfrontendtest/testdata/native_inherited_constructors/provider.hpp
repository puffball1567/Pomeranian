#pragma once
#include <cstdint>

namespace provider {
inline namespace v2 {
class Counter {
    std::uint64_t value;

public:
    using Small = std::uint16_t;

    explicit Counter(Small initial) noexcept : value(initial + 1) {}
    explicit Counter(std::uint64_t initial) noexcept : value(initial + 100) {}

    std::uint64_t read() const & noexcept { return value; }
};
}
using PublicCounter = Counter;
}
