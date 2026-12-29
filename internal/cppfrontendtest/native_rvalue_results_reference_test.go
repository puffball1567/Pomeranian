package cppfrontendtest

const nativeRvalueCPP = `#include <array>
#include <bit>
#include <iostream>
// @moves(value)
static bool copy_m0(native_ref_results::Number value){return std::move(value).take_bool();}
// @moves(value)
static bool copy_c0(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_bool();}
// @moves(value)
static std::int8_t copy_m1(native_ref_results::Number value){return std::move(value).take_i8();}
// @moves(value)
static std::int8_t copy_c1(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_i8();}
// @moves(value)
static std::uint8_t copy_m2(native_ref_results::Number value){return std::move(value).take_u8();}
// @moves(value)
static std::uint8_t copy_c2(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_u8();}
// @moves(value)
static std::int16_t copy_m3(native_ref_results::Number value){return std::move(value).take_i16();}
// @moves(value)
static std::int16_t copy_c3(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_i16();}
// @moves(value)
static std::uint16_t copy_m4(native_ref_results::Number value){return std::move(value).take_u16();}
// @moves(value)
static std::uint16_t copy_c4(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_u16();}
// @moves(value)
static std::int32_t copy_m5(native_ref_results::Number value){return std::move(value).take_i32();}
// @moves(value)
static std::int32_t copy_c5(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_i32();}
// @moves(value)
static std::uint32_t copy_m6(native_ref_results::Number value){return std::move(value).take_u32();}
// @moves(value)
static std::uint32_t copy_c6(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_u32();}
// @moves(value)
static std::int64_t copy_m7(native_ref_results::Number value){return std::move(value).take_i64();}
// @moves(value)
static std::int64_t copy_c7(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_i64();}
// @moves(value)
static std::uint64_t copy_m8(native_ref_results::Number value){return std::move(value).take_u64();}
// @moves(value)
static std::uint64_t copy_c8(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_u64();}
// @moves(value)
static float copy_m9(native_ref_results::Number value){return std::move(value).take_f32();}
// @moves(value)
static float copy_c9(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_f32();}
// @moves(value)
static double copy_m10(native_ref_results::Number value){return std::move(value).take_f64();}
// @moves(value)
static double copy_c10(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_f64();}
// @moves(value)
static native_ref_results::Mode copy_m11(native_ref_results::Number value){return std::move(value).take_mode();}
// @moves(value)
static native_ref_results::Mode copy_c11(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).take_mode();}
// @moves(value)
static void discard_mut(native_ref_results::Number value){std::move(value).finish_self();}
// @moves(value)
static void discard_const(native_ref_results::Number value){static_cast<const native_ref_results::Number&&>(value).finish_self();}
struct RvalueReferenceResult{std::array<std::uint64_t,22> words;std::array<float,2> narrow;std::array<double,2> wide;std::array<std::uint64_t,3> state;};
static RvalueReferenceResult native_rvalue_reference(std::uint64_t x,std::uint64_t y){
 native_ref_results::reset();RvalueReferenceResult out{};
 {using native_ref_results::Number;
 Number m0(x);out.words[0]=copy_m0(std::move(m0))?UINT64_C(1):UINT64_C(0);
 Number c0(x);out.words[1]=copy_c0(std::move(c0))?UINT64_C(1):UINT64_C(0);
 Number m1(x);out.words[2]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_m1(std::move(m1))));
 Number c1(x);out.words[3]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_c1(std::move(c1))));
 Number m2(x);out.words[4]=static_cast<std::uint64_t>(copy_m2(std::move(m2)));
 Number c2(x);out.words[5]=static_cast<std::uint64_t>(copy_c2(std::move(c2)));
 Number m3(x);out.words[6]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_m3(std::move(m3))));
 Number c3(x);out.words[7]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_c3(std::move(c3))));
 Number m4(x);out.words[8]=static_cast<std::uint64_t>(copy_m4(std::move(m4)));
 Number c4(x);out.words[9]=static_cast<std::uint64_t>(copy_c4(std::move(c4)));
 Number m5(x);out.words[10]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_m5(std::move(m5))));
 Number c5(x);out.words[11]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_c5(std::move(c5))));
 Number m6(x);out.words[12]=static_cast<std::uint64_t>(copy_m6(std::move(m6)));
 Number c6(x);out.words[13]=static_cast<std::uint64_t>(copy_c6(std::move(c6)));
 Number m7(x);out.words[14]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_m7(std::move(m7))));
 Number c7(x);out.words[15]=static_cast<std::uint64_t>(static_cast<std::int64_t>(copy_c7(std::move(c7))));
 Number m8(x);out.words[16]=static_cast<std::uint64_t>(copy_m8(std::move(m8)));
 Number c8(x);out.words[17]=static_cast<std::uint64_t>(copy_c8(std::move(c8)));
 Number m9(x);out.narrow[0]=copy_m9(std::move(m9));
 Number c9(x);out.narrow[1]=copy_c9(std::move(c9));
 Number m10(x);out.wide[0]=copy_m10(std::move(m10));
 Number c10(x);out.wide[1]=copy_c10(std::move(c10));
 Number m11(x);out.words[18]=static_cast<std::uint64_t>(copy_m11(std::move(m11)));
 Number c11(x);out.words[19]=static_cast<std::uint64_t>(copy_c11(std::move(c11)));
 Number value(x);value.view_self();static_cast<const Number&>(value).view_self();const auto saved=value.bump_rvalue();value+=y;out.words[20]=saved;out.words[21]=static_cast<const Number&>(value).alias_rvalue();
 Number first(x);discard_mut(std::move(first));Number second(x);discard_const(std::move(second));}
 out.state={native_ref_results::live_count(),native_ref_results::created_count(),native_ref_results::released_count()};return out;
}
`
