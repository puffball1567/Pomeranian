// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include "storage.cpp"

// Keep the private functions in storage.pome observable at O2.
// The compiler assigns their internal ordinals in declaration order.
using List = std::vector<kir_owned_scalar<std::uint64_t>>;
extern "C" void swapStorage(List& left, List& right) noexcept {
  kir_library_callable_0(left, right);
}
extern "C" bool isEmpty(const List& items) noexcept {
  return kir_library_callable_1(items);
}
extern "C" bool swapElements(List& items, uint64_t i, uint64_t j) noexcept {
  return kir_library_callable_2(items, i, j);
}
extern "C" bool exchangeElements(List& left, List& right, uint64_t i, uint64_t j) noexcept {
  return kir_library_callable_3(left, right, i, j);
}
extern "C" uint64_t readDefault(const List& items, int64_t i, uint64_t fallback) noexcept {
  return kir_library_callable_4(items, i, fallback);
}
extern "C" uint64_t relativeDefault(const List& items, int64_t i, uint64_t fallback) noexcept {
  return kir_library_callable_5(items, i, fallback);
}
