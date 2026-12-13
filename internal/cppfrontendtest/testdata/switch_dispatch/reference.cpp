// @koichiro file
#include <cstdint>
#include <memory>
#include <utility>

using Number = std::int64_t;
using Box = std::unique_ptr<Number>;

struct Ticket {
  Box value;
  Number tag;
};

Number take(Box p, Number& trace, Number digit) {
  trace = trace * 10 + digit;
  return *p;
}

Number match(Ticket ticket, Number& trace) {
  return take(std::move(ticket.value), trace, ticket.tag);
}

Number pick(Number key, Box p, Number& trace) {
  if (key == 0) return *p;
  return key == take(std::move(p), trace, 4) ? 20 : 30;
}

Number evaluate(Number x, std::uint64_t bits) {
  Number trace = 0;
  const auto key = x % 5;
  auto subject = std::make_unique<Number>(key);
  auto first = std::make_unique<Number>(-1);
  Ticket last{std::make_unique<Number>(2), 3};
  Number score = 0;
  Number retained = 0;
  const auto selected = take(std::move(subject), trace, 1);
  if (selected == 0) {
    score = *first + *last.value;
    retained = *first;
  } else if (selected == take(std::move(first), trace, 2)) {
    score = *last.value + 10;
    retained = 11;
  } else {
    score = selected == match(std::move(last), trace) ? 3 : 103;
    retained = 22;
  }
  score += retained + pick(key, std::make_unique<Number>(-2), trace);
  auto next = std::make_unique<Number>(1);
  if (key == -1) {
    score += *next + 7;
  } else if (key == take(std::move(next), trace, 5)) {
    score += 7;
  }
  Number remaining = 0;
  for (Number i = 1; i <= 2; ++i) {
    const bool label = i == 1 && take(std::make_unique<Number>(remaining), trace, 6) == 0;
    if (((bits & 1) == 0) == label) {
      remaining = i;
      continue;
    }
    remaining = i + 1;
    score += remaining;
  }
  auto fallback = std::make_unique<Number>(1);
  if (key == 0) {
    score += *fallback + 4 + 8;
  } else if (key == take(std::move(fallback), trace, 7)) {
    score += 8;
  } else {
    score += key == -2 ? 16 : 12;
  }
  return (score + remaining) * 100000000 + trace;
}
