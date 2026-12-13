// @koichiro
// @spatial
// @initcheck
#include "api.hpp"
#include <iostream>

void show_defaults() {
    const auto plain = sdk::Plain();
    const auto derived = sdk::Handle();
    const auto defaulted = sdk::Defaulted();
    std::cout << plain.read() << '\n'
              << derived.read() << '\n'
              << defaulted.read() << '\n'
              << sdk::live_count() << '\n';
}

int main() {
    show_defaults();
    std::cout << sdk::live_count() << '\n'
              << sdk::released_count() << '\n';
}
