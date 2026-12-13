#pragma once
#include <cstdint>

namespace provider {
inline namespace v1 {
class Number {
    std::uint64_t value;

public:
    using Wide = std::uint64_t;
    explicit Number(Wide initial) noexcept : value(initial) {}
    explicit operator Wide() const & noexcept { return value; }
    explicit operator Wide() & noexcept { return value += 5; }
    explicit operator std::uint16_t() && noexcept {
        return static_cast<std::uint16_t>(value + 7);
    }

protected:
    explicit operator bool() const & noexcept { return value != 0; }
};
}
using PublicNumber = Number;
}
