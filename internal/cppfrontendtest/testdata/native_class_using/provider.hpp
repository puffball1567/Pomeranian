#pragma once
#include <cstdint>

namespace provider {
inline namespace v2 {
class Counter {
    std::uint64_t value;

public:
    explicit Counter(std::uint64_t initial) noexcept : value(initial) {}
    void adjust(std::uint64_t delta) & noexcept { value += delta; }
    std::uint16_t choose(std::uint16_t input) const & noexcept { return input; }
    std::uint64_t choose(std::uint64_t input) const & noexcept { return input; }
    std::uint64_t take() && noexcept { return value + 1; }
    static std::uint64_t status() noexcept { return 11; }

protected:
    std::uint64_t read() const & noexcept { return value; }
};
}
using PublicCounter = Counter;
}
