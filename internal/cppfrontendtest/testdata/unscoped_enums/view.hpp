#pragma once
#include "device.hpp"
namespace view {
using Status = device::State;
inline Status echo(Status value) noexcept { return value; }
}
