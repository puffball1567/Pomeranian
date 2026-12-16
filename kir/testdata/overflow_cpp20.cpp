// All 64-bit unsigned products fit in unsigned __int128. Use a signed
// intermediate for unsigned subtraction so a negative result stays visible.
template <char Op, class T, class Checked>
static bool overflow_matches(T x, T y, Checked checked, T saturated) {
  using Wide = std::conditional_t<Op == '*' && std::is_unsigned_v<T>,
                                  unsigned __int128, __int128>;
  const Wide a = x, b = y;
  const Wide exact = Op == '+' ? a + b : Op == '-' ? a - b : a * b;
  const Wide low = std::numeric_limits<T>::lowest();
  const Wide high = std::numeric_limits<T>::max();
  const bool overflow = exact < low || exact > high;
  const Wide clamped = exact < low ? low : (exact > high ? high : exact);
  return checked.F0 == overflow && checked.F1 == static_cast<T>(exact)
      && saturated == static_cast<T>(clamped);
}
