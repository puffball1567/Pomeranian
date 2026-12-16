template <typename T, typename Transform>
static bool check_reversal(Transform transform) {
  const auto compare = [&](T x) {
    std::uint64_t bits = 0, bytes = 0;
    const auto raw = static_cast<std::uint64_t>(x);
    for (unsigned i = 0; i < sizeof(T) * CHAR_BIT; ++i)
      bits = (bits << 1) | ((raw >> i) & 1);
    for (unsigned i = 0; i < sizeof(T); ++i)
      bytes = (bytes << 8) | ((raw >> (8 * i)) & 255);
    return transform(x, static_cast<T>(bits), static_cast<T>(bytes)) &&
           kir_reverse_word<T, true>(x) == bits &&
           kir_reverse_word<T, false>(x) == bytes;
  };
  if constexpr (sizeof(T) <= 2) {
    for (std::uint32_t n = 0; n <= std::numeric_limits<T>::max(); ++n)
      if (!compare(static_cast<T>(n))) return false;
  } else {
    for (unsigned i = 0; i < sizeof(T) * CHAR_BIT; ++i) {
      const T bit = T(1) << i;
      if (!compare(bit) || !compare(static_cast<T>(~bit))) return false;
    }
    std::uint64_t pattern = 1;
    for (unsigned i = 0; i < 4096; ++i) {
      pattern = pattern * 6364136223846793005ULL + 1;
      if (!compare(static_cast<T>(pattern))) return false;
    }
  }
  return true;
}
