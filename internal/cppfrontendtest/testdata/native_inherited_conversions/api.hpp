#pragma once
#include "provider.hpp"
#include <memory>
#include <utility>

namespace native_conversions {
inline std::uint64_t live = 0;
inline std::uint64_t released = 0;

struct Bridge : provider::PublicNumber {
    using Parent = provider::PublicNumber;
    explicit Bridge(std::uint64_t initial) noexcept : Parent(initial) {}
    using Parent::operator bool;
};

struct Auxiliary {
    explicit operator std::int32_t() const & noexcept { return -13; }
};

// @raii
class Owner : public Bridge, public Auxiliary {
    std::unique_ptr<std::uint64_t> marker;

    void count_release() const noexcept {
        if (marker) {
            --live;
            ++released;
        }
    }

public:
    using Bridge::operator bool;

    explicit Owner(std::uint64_t initial) noexcept
        : Bridge(initial), marker(std::make_unique<std::uint64_t>(initial)) {
        ++live;
    }
    Owner(const Owner&) = delete;
    Owner(Owner&&) noexcept = default;
    Owner& operator=(Owner&& other) noexcept {
        if (this != &other) {
            count_release();
            Bridge::operator=(std::move(other));
            marker = std::move(other.marker);
        }
        return *this;
    }
    ~Owner() noexcept { count_release(); }
};

using Handle = Owner;
inline std::uint64_t live_count() noexcept { return live; }
inline std::uint64_t released_count() noexcept { return released; }
}

namespace sdk = native_conversions;
