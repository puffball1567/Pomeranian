#pragma once
#include <cstdint>

namespace engine {
inline namespace v1 {
enum class State : std::uint16_t { Waiting = 7, Running = 42 };
using Current = State;
typedef Current Historical;
using StatePointer = State*;
using ConstState = const State;
enum Legacy : std::uint16_t { LegacyValue = 7 };
using LegacyAlias = Legacy;
}
}

namespace schema {
using engine::Current;
using engine::Historical;
}
