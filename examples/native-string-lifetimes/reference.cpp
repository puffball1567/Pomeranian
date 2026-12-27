// @koichiro file
// @spatial file
// @initcheck file
#include "api.hpp"
#include <cstdio>

using namespace string_arrays;

bool cycle() {
  const std::string x = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
  const std::string y = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210";
  const Rows input{x, y};
  Holder owner{Rows{input}};
  const Rows saved = owner.read();
  const Rows replacement{y, x};
  owner.replace_move(Rows{replacement});
  return saved == input && owner.read() == replacement && input[0] == x && input[1] == y;
}

int main() {
  reset();
  for (int i = 0; i < 1024; ++i) {
    if (!cycle() || live_count() != 0) return 1;
  }
  if (created_count() != 1024 || released_count() != created_count() || moved_count() != created_count()) return 2;
  std::printf("%llu\n", static_cast<unsigned long long>(released_count()));
}
