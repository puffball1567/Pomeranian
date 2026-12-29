// @koichiro file
// @spatial file
// @initcheck file
#include <atomic>
#include <cstdint>
#include <iostream>
#include <memory>

template<class T>
std::int64_t probe(T value) {
    alignas(std::atomic_ref<T>::required_alignment) T scalar = value;
    auto shared = std::make_shared<std::atomic<T>>(value);
    const auto alias = shared;
    shared.reset();
    if (alias->load() != scalar) return -2;
    return (std::atomic_ref<T>(scalar).is_lock_free() ? 2 : 0)
         + (alias->is_lock_free() ? 1 : 0);
}

int main() {
    std::int64_t mask = probe(true);
    mask = mask * 4 + probe<std::int8_t>(17);
    mask = mask * 4 + probe<std::uint8_t>(17);
    mask = mask * 4 + probe<std::int16_t>(17);
    mask = mask * 4 + probe<std::uint16_t>(17);
    mask = mask * 4 + probe<std::int32_t>(17);
    mask = mask * 4 + probe<std::uint32_t>(17);
    mask = mask * 4 + probe<std::int64_t>(17);
    mask = mask * 4 + probe<std::uint64_t>(17);
    std::cout << mask << '\n';
}
