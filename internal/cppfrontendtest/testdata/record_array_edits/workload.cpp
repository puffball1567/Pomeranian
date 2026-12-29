// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <cstdio>
#include <vector>

namespace {
using Cells = std::vector<std::uint32_t>;
struct Grid {
    Cells cells;
    std::int64_t count;
};

std::uint32_t twice(std::uint32_t x) noexcept { return x * 2; }

std::uint32_t read(const Cells& cells, std::int64_t i) noexcept {
    if (i < 0 || std::size_t(i) >= cells.size()) return 0;
    return cells.at(std::size_t(i));
}

std::uint32_t at(const Grid& grid, std::int64_t i) noexcept {
    return read(grid.cells, i);
}

Grid touch(const Grid& grid) noexcept {
    auto next = grid;
    ++next.count;
    return next;
}

std::int64_t result() noexcept {
    Grid grid{};
    Cells values;
    for (std::int64_t i = 0; i < 25000; ++i) {
        grid.cells.push_back(std::uint32_t(i));
        values.push_back(twice(std::uint32_t(i)));
    }
    std::int64_t total = 0;
    for (std::int64_t i = 0; i < 25000; ++i) {
        const auto value = read(values, i);
        if (std::size_t(i) < grid.cells.size()) grid.cells.at(std::size_t(i)) = value;
        total += at(grid, i);
    }
    for (std::int64_t i = 0; i < 250; ++i) grid = touch(grid);
    return total + grid.count;
}
}

int main() {
    return std::printf("%lld\n", static_cast<long long>(result())) < 0 ? 1 : 0;
}
