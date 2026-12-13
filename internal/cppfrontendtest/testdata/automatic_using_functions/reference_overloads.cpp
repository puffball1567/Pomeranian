#include "api.hpp"
#include <iostream>

int main() {
    using engine::Mode;
    constexpr auto signed_value = static_cast<std::int64_t (*)(std::int64_t) noexcept>(&service::overload);
    constexpr auto unsigned_value = static_cast<std::uint16_t (*)(std::uint16_t) noexcept>(&service::overload);
    constexpr auto direct = static_cast<std::int64_t (*)(std::int64_t) noexcept>(&service::mixed);
    constexpr auto forwarded = static_cast<std::uint16_t (*)(std::uint16_t) noexcept>(&service::mixed);
    constexpr auto read_copy = static_cast<std::uint16_t (*)(Mode) noexcept>(&service::inspect);
    constexpr auto read_ref = static_cast<std::uint16_t (*)(const Mode&) noexcept>(&service::inspect);
    std::cout << signed_value(5) << '\n'
              << unsigned_value(5) << '\n'
              << direct(5) << '\n'
              << forwarded(5) << '\n'
              << read_copy(Mode::Waiting) << '\n'
              << read_ref(Mode::Waiting) << '\n';
}
