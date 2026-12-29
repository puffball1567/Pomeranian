package cppfrontendtest

// Direct C++ casts select the native declarations without generated adapters.
// Floating results are compared by bits, not formatted decimal strings.
const scalarConversionReference = `
#include <array>
#include <bit>
#include <iostream>
struct ConversionReference{std::array<std::uint64_t,12> words;float narrow;double wide;std::array<std::uint64_t,3> state;};
static ConversionReference conversion_reference(std::uint64_t x){
 using scalar_conversions::Number;scalar_conversions::reset();ConversionReference result{};
 {Number a(x);const Number& view=a;
 result.words={static_cast<bool>(view)?UINT64_C(1):UINT64_C(0),
 static_cast<std::uint64_t>(static_cast<std::int64_t>(static_cast<std::int8_t>(view))),static_cast<std::uint8_t>(view),
 static_cast<std::uint64_t>(static_cast<std::int64_t>(static_cast<std::int16_t>(view))),static_cast<std::uint16_t>(view),
 static_cast<std::uint64_t>(static_cast<std::int64_t>(static_cast<std::int32_t>(view))),static_cast<std::uint32_t>(view),
 static_cast<std::uint64_t>(static_cast<std::int64_t>(view)),static_cast<std::uint64_t>(view),0,0,0};
 result.narrow=static_cast<float>(view);result.wide=static_cast<double>(view);
 result.words[9]=static_cast<std::uint64_t>(a);
 Number r(x+1);const Number c(x+2);result.words[10]=static_cast<std::uint64_t>(std::move(r));result.words[11]=static_cast<std::uint64_t>(std::move(c));}
 result.state={scalar_conversions::live_count(),scalar_conversions::created_count(),scalar_conversions::released_count()};return result;
}
`
