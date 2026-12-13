#pragma once
#include "provider.hpp"
#include <memory>
#include <utility>

namespace native_constructors {
inline std::uint64_t live = 0;
inline std::uint64_t released = 0;

// @raii
class Marker {
    std::unique_ptr<std::uint64_t> payload;

    void count_release() const noexcept {
        if (payload) {
            --live;
            ++released;
        }
    }

public:
    Marker() noexcept : payload(std::make_unique<std::uint64_t>(11)) { ++live; }
    Marker(const Marker&) = delete;
    Marker(Marker&&) noexcept = default;
    Marker& operator=(Marker&& other) noexcept {
        if (this != &other) {
            count_release();
            payload = std::move(other.payload);
        }
        return *this;
    }
    ~Marker() noexcept { count_release(); }
    std::uint64_t value() const noexcept { return *payload; }
};

struct Intermediate : provider::PublicCounter {
    using Parent = provider::PublicCounter;
    using Parent::Parent;
};

class Owner : public Intermediate {
    using Intermediate::Intermediate;
    Marker marker;

public:
    explicit Owner(std::uint64_t initial) noexcept : Intermediate(initial + 3) {}

    std::uint64_t total() const & noexcept { return read() + marker.value(); }
};

using Handle = Owner;

inline std::uint64_t live_count() noexcept { return live; }
inline std::uint64_t released_count() noexcept { return released; }
}

namespace sdk = native_constructors;
