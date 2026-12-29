// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <utility>
#include <vector>

struct Grid {
    std::vector<std::uint32_t> cells;
    std::int64_t first;
    std::int64_t second;
};

Grid swap_fields(const Grid& input) {
    Grid result = input;
    std::swap(result.first, result.second);
    return result;
}

Grid advance(const Grid& input) {
    Grid result = input;
    ++result.second;
    return result;
}

int main() {
    const Grid input{{21, 42}, 3, 7};
    const auto swapped = swap_fields(input);
    const auto advanced = advance(swapped);
    std::cout << input.first * 10000 + swapped.first * 1000 + swapped.second * 100
                 + advanced.second * 10 + advanced.cells.at(1) << '\n';
}
