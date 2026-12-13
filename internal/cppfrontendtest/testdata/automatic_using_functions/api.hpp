#pragma once
#include "provider.hpp"

namespace facade {
namespace origin = ::engine;
inline namespace v2 {
using origin::advance;
using origin::sum;
}
}

namespace service {
using facade::advance;
using facade::sum;
using engine::overload;
using engine::mixed;
using engine::inspect;
using engine::mayThrow;
using engine::borrow;
using engine::internal;

inline std::int64_t mixed(std::int64_t n) noexcept { return n + 1; }
}

namespace engine {
inline namespace v1 {
inline std::uint64_t overload(std::uint64_t n) noexcept { return n + 100; }
}
}
