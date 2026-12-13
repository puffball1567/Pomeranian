#pragma once
#include "provider.hpp"

namespace short_engine = ::engine;
namespace api = short_engine::control;

namespace facade {
inline namespace v2 {
namespace exposed = ::api;
}
}

namespace tools {
struct Monitor {
    static std::int64_t status() noexcept { return 4; }
};
}

namespace unrelated {
namespace tools = ::api;
}
