#pragma once
#include "provider.hpp"

namespace native_defaults {
struct Plain {
    std::uint64_t value;
    std::uint64_t read() const & noexcept { return value; }
};

struct Derived : provider::Base {
    using Base = provider::Base;
    using Base::Base;
    std::uint64_t offset = 2;
    std::uint64_t read() const & noexcept { return value() + offset; }
};
using Handle = Derived;

struct Defaulted {
    Defaulted() = default;
    provider::Resource resource;
    std::uint64_t read() const & noexcept { return resource.value(); }
};

inline std::uint64_t live_count() noexcept { return provider::live; }
inline std::uint64_t released_count() noexcept { return provider::releases; }
}

namespace sdk = native_defaults;
