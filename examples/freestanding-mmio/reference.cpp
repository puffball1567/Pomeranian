// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <cstdio>
#include <memory>
#include <sys/mman.h>

extern "C" std::uint32_t source_fn_0() noexcept;

namespace {
constexpr std::uintptr_t control_address = 0x40001000;
constexpr std::uintptr_t status_address = 0x40001004;

std::uint32_t reference() {
  *reinterpret_cast<volatile std::uint32_t*>(control_address) = 42;
  return *reinterpret_cast<volatile std::uint32_t*>(status_address);
}

bool agrees(volatile std::uint32_t& control, volatile std::uint32_t& status, std::uint32_t initial) {
  status = initial;
  control = 0;
  const auto expected = reference();
  const auto written = control;
  control = 0;
  const auto actual = source_fn_0();
  return expected == initial && written == 42 && actual == expected && control == written && status == initial;
}
}

int main() {
  constexpr std::size_t size = 4096;
  auto* const address = reinterpret_cast<void*>(control_address);
  auto* const mapping = mmap(address, size, PROT_READ | PROT_WRITE,
                             MAP_PRIVATE | MAP_ANONYMOUS | MAP_FIXED_NOREPLACE, -1, 0);
  if (mapping == MAP_FAILED) return 1;
  if (mapping != address) {
    munmap(mapping, size);
    return 2;
  }
  auto& control = *std::construct_at(static_cast<std::uint32_t*>(mapping));
  auto& status = *std::construct_at(reinterpret_cast<std::uint32_t*>(status_address));
  const bool matches = agrees(control, status, 0) && agrees(control, status, 42) &&
                       agrees(control, status, UINT32_MAX);
  if (munmap(mapping, size) != 0) return 3;
  if (!matches) return 4;
  std::puts("MMIO matches handwritten C++");
}
