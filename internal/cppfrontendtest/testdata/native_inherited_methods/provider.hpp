#pragma once
#include <cstdint>

namespace vendor {
inline namespace v1 {
class Counter {
    std::uint64_t value;

public:
    explicit Counter(std::uint64_t initial) noexcept : value(initial) {}

    std::uint64_t read() const & noexcept { return value; }
    void adjust(std::uint64_t increment) & noexcept { value += increment; }
    std::uint64_t take() && noexcept { return value + 1; }
    static std::uint64_t scale(std::uint64_t input) noexcept { return input * 3; }
};
}
using PublicCounter = Counter;
}
