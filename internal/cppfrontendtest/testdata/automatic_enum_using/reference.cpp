#include "api.hpp"
#include <iostream>
#include <type_traits>

static_assert(std::is_same_v<service::Mode, model::Mode>);
static_assert(service::Mode::Ready == model::Mode::Ready);

int main() {
    const model::Mode ready = service::next(service::Mode::Idle);
    const service::Mode idle = service::next(model::Mode::Ready);
    std::cout << static_cast<std::uint16_t>(service::Mode::Ready) << '\n'
              << static_cast<std::uint16_t>(ready) << '\n'
              << static_cast<std::uint16_t>(idle) << '\n';
}
