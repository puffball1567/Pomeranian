#pragma once
#include "provider.hpp"
#include <memory>
#include <utility>

namespace native_using {
inline std::uint64_t live = 0;
inline std::uint64_t released = 0;

struct Left : provider::PublicCounter {
    using Parent = provider::PublicCounter;
    explicit Left(std::uint64_t initial) noexcept : Parent(initial) {}
    using Counter::read;
    using Parent::choose;
};

struct Right {
    std::uint64_t read() const & noexcept { return 2; }
};

// @raii
struct Owner : Left, Right {
    using Left::read, Left::choose;
    using Left::adjust;
    using Left::take;
    using Left::status;

    explicit Owner(std::uint64_t initial) noexcept
        : Left(initial), marker(std::make_unique<std::uint64_t>(initial)) {
        ++live;
    }
    Owner(const Owner&) = delete;
    Owner(Owner&&) noexcept = default;
    Owner& operator=(Owner&& other) noexcept {
        if (this != &other) {
            count_release();
            Left::operator=(std::move(other));
            marker = std::move(other.marker);
        }
        return *this;
    }
    ~Owner() noexcept { count_release(); }

    std::uint64_t choose(std::uint64_t input) const & noexcept { return input + 100; }

private:
    std::unique_ptr<std::uint64_t> marker;

    void count_release() const noexcept {
        if (marker) {
            --live;
            ++released;
        }
    }
};

inline std::uint64_t live_count() noexcept { return live; }
inline std::uint64_t released_count() noexcept { return released; }
}

namespace sdk = native_using;
