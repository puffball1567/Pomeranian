#pragma once
#include <cstdint>
#include <memory>
#include <utility>

#ifndef POME_CTOR_NOTHROW
#define POME_CTOR_NOTHROW 1
#endif
#ifndef POME_MEMBER_NOTHROW
#define POME_MEMBER_NOTHROW 1
#endif

namespace computed_constructors {
inline constexpr bool narrow_nothrow = POME_CTOR_NOTHROW == 1;
inline constexpr bool member_nothrow = POME_MEMBER_NOTHROW == 1;
inline std::uint64_t live = 0;
inline std::uint64_t released = 0;

// @raii
class Value {
    struct Payload {};
    std::unique_ptr<std::uint64_t> data;

    Value(std::uint64_t value, Payload) noexcept
        : data(std::make_unique<std::uint64_t>(value)) {
        ++live;
    }

    void count_release() const noexcept {
        if (data) {
            --live;
            ++released;
        }
    }

public:
    explicit Value(std::uint16_t seed) noexcept(narrow_nothrow && (sizeof(seed) == 2))
        : Value(static_cast<std::uint64_t>(seed) + 1, Payload{}) {}
    explicit Value(std::uint64_t seed) noexcept(sizeof(seed) == 8)
        : Value(seed + 100, Payload{}) {}
    explicit Value(const std::int32_t& seed) noexcept(sizeof(seed) == 4)
        : Value(static_cast<std::uint64_t>(static_cast<std::int64_t>(seed) + 50), Payload{}) {}

    Value(const Value&) = delete;
    Value(Value&&) noexcept = default;
    Value& operator=(Value&& other) noexcept {
        if (this != &other) {
            count_release();
            data = std::move(other.data);
        }
        return *this;
    }
    ~Value() noexcept { count_release(); }
    std::uint64_t read() const & noexcept { return *data; }
};

struct Offset {
    Offset() noexcept(member_nothrow) {}
    std::uint64_t value = 7;
};

struct Derived : Value {
    using Parent = Value;
    using Parent::Parent;
    Offset offset;
    std::uint64_t read() const & noexcept { return Value::read() + offset.value; }
};
using Handle = Derived;

inline std::uint64_t live_count() noexcept { return live; }
inline std::uint64_t released_count() noexcept { return released; }
}
