#pragma once
#include <cstdint>
#include <memory>
#include <utility>

namespace provider {
inline namespace v1 {
inline std::uint64_t live = 0;
inline std::uint64_t releases = 0;

// @raii
class Resource {
    std::unique_ptr<std::uint64_t> payload;

    void count_release() const noexcept {
        if (payload) {
            --live;
            ++releases;
        }
    }

public:
    Resource() noexcept : Resource(11) {}
    explicit Resource(std::uint64_t initial) noexcept
        : payload(std::make_unique<std::uint64_t>(initial)) {
        ++live;
    }
    Resource(const Resource&) = delete;
    Resource(Resource&&) noexcept = default;
    Resource& operator=(Resource&& other) noexcept {
        if (this != &other) {
            count_release();
            payload = std::move(other.payload);
        }
        return *this;
    }
    ~Resource() noexcept { count_release(); }
    std::uint64_t value() const & noexcept { return *payload; }
};
}
using Base = Resource;
}
