#pragma once
#include "provider.hpp"
#include <memory>
#include <utility>

namespace native_counters {
inline std::uint64_t live = 0;
inline std::uint64_t released = 0;

struct Observe : virtual vendor::PublicCounter {
    explicit Observe(std::uint64_t initial) noexcept : Counter(initial) {}
};

struct Inspect : virtual vendor::PublicCounter {
    explicit Inspect(std::uint64_t initial) noexcept : Counter(initial) {}
    std::uint64_t inspect() const & noexcept { return read() + 9; }
};

// @raii
class Owner : public Observe, public Inspect {
    std::unique_ptr<std::uint64_t> marker;

    void count_release() const noexcept {
        if (marker) {
            --live;
            ++released;
        }
    }

public:
    explicit Owner(std::uint64_t initial) noexcept
        : Counter(initial), Observe(initial), Inspect(initial),
          marker(std::make_unique<std::uint64_t>(initial)) {
        ++live;
    }
    Owner(const Owner&) = delete;
    Owner(Owner&&) noexcept = default;
    Owner& operator=(Owner&& other) noexcept {
        if (this != &other) {
            count_release();
            Counter::operator=(std::move(other));
            marker = std::move(other.marker);
        }
        return *this;
    }
    ~Owner() noexcept { count_release(); }
};

inline std::uint64_t live_count() noexcept { return live; }
inline std::uint64_t released_count() noexcept { return released; }
}

namespace sdk = native_counters;
