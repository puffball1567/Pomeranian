// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>
#include <utility>

std::uint64_t work() {
    published::objects::Item first(20);
    first.set(42);
    auto second = facade::v2::objects::Item::make(first.read() + 2);
    std::cout << first.read() << '\n'
              << static_cast<unsigned>(published::objects::Item::State::Ready) << '\n';
    return published::objects::Item::take(std::move(second));
}

int main() {
    std::cout << work() << '\n'
              << counters::live_count() << '\n'
              << counters::released_count() << '\n';
}
