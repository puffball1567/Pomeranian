#pragma once
#include <cstdint>
#include <memory>
#include <utility>

namespace operator_provider {
inline namespace v2 {
inline std::uint64_t live = 0;
inline std::uint64_t released = 0;

// @raii
class Value {
    std::unique_ptr<std::uint64_t> payload;

    void count_release() const noexcept {
        if (payload) {
            --live;
            ++released;
        }
    }

public:
    explicit Value(std::uint64_t value) noexcept : payload(std::make_unique<std::uint64_t>(value)) {
        ++live;
    }
    Value(const Value&) = delete;
    Value(Value&&) noexcept = default;
    Value& operator=(Value&& other) noexcept {
        if (this != &other) {
            count_release();
            payload = std::move(other.payload);
        }
        return *this;
    }
    ~Value() noexcept { count_release(); }

    std::uint64_t operator=(std::uint64_t value) & noexcept { return *payload = value; }
    std::uint64_t operator+(std::uint16_t rhs) const & noexcept { return *payload + rhs; }
    std::uint64_t operator+(std::uint64_t rhs) const & noexcept { return *payload + rhs + 100; }
    std::uint64_t operator()(std::uint64_t factor) && noexcept { return *payload * factor; }

protected:
    std::uint64_t operator[](std::uint16_t index) const & noexcept { return *payload + index * 2; }
};
}
}

namespace operator_example {
struct Mid : operator_provider::Value {
    using Base = operator_provider::Value;
    using Base::Base;
    using Base::operator[];
    using Base::operator=;
};
struct Alternate {
    std::uint64_t operator[](std::uint16_t index) const & noexcept { return index + 90; }
};
struct Owner : Mid, Alternate {
    using Mid::Mid;
    using Mid::operator[];
    using Mid::operator+;
    using Mid::operator=;
    std::uint64_t operator+(std::uint64_t rhs) const & noexcept { return rhs + 200; }
};
using Handle = Owner;

inline std::uint64_t live_count() noexcept { return operator_provider::live; }
inline std::uint64_t released_count() noexcept { return operator_provider::released; }
}

namespace sdk = operator_example;
