// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <vector>

struct Grid {
    std::vector<std::uint32_t> cells;
    std::int64_t count;
};
struct View {
    Grid grid;
    std::vector<std::uint32_t> other;
};
struct Edit {
    std::int64_t x, y;
};
std::uint32_t at(const Grid& grid, std::size_t index) { return grid.cells.at(index); }
Grid touch(const Grid& grid) {
    auto next = grid;
    ++next.count;
    return next;
}
std::uint32_t twice(std::uint32_t n) { return n * 2; }

int main() {
    View view{};
    std::vector<std::uint32_t> values;
    std::vector<Edit> edits;
    for (std::uint32_t i = 0; i < 4096; ++i) {
        edits.push_back({i, i + 1});
        view.grid.cells.push_back(i);
        values.push_back(twice(i));
        values.push_back(i == 0 ? 5 : twice(i));
    }
    const auto original = view.grid;
    for (int i : {12, -1, 4096}) {
        if (i >= 0 && std::size_t(i) < view.grid.cells.size())
            view.grid.cells.at(i) = i == 12 ? twice(21) : 88;
    }
    view.grid.cells.at(2) = values.at(1);
    const auto previous = view.grid.cells.at(12);
    view.grid.cells.push_back(previous);
    view.other = view.grid.cells;
    view.other.push_back(100);
    const auto changed = touch(view.grid);
    std::int64_t total = 0;
    for (std::size_t i = 0; i < 4096; ++i) {
        const auto edit = edits.at(i % 3 == 0 ? i : 4095 - i);
        total += edit.x + edit.y;
    }
    std::cout << at(changed, 12) + at(original, 12) + at(changed, 2) + changed.count
                 + at(changed, 4096) + original.count + view.grid.cells.size() + view.other.size() + values.size()
                 + values.at(1) + values.at(8191) + total << '\n';
}
