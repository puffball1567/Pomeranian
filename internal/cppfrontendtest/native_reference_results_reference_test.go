package cppfrontendtest

const nativeReferenceCPP = `
#include <array>
#include <bit>
#include <iostream>
// @moves(value)
static std::uint64_t copied_finish(native_ref_results::Number value){return static_cast<const native_ref_results::Number&&>(value).finish();}
// @moves(value)
static std::uint64_t copied_mutable_finish(native_ref_results::Number value){return std::move(value).finish_mut();}
// @moves(value)
static void discarded_touch(native_ref_results::Number value){std::move(value).touch();}
// @moves(value)
static void discarded_inspect(native_ref_results::Number value){static_cast<const native_ref_results::Number&&>(value).inspect_r();}
struct ReferenceResult{std::array<std::uint64_t,14> words;float narrow;double wide;std::array<std::uint64_t,3> state;};
static ReferenceResult native_reference(std::uint64_t x,std::uint64_t y){
 using native_ref_results::Number;native_ref_results::reset();ReferenceResult out{};
 {Number a(x);const auto& view=a;view.inspect();
 out.words={view.read_bool()?UINT64_C(1):UINT64_C(0),static_cast<std::uint64_t>(static_cast<std::int64_t>(view.read_i8())),view.read_u8(),static_cast<std::uint64_t>(static_cast<std::int64_t>(view.read_i16())),view.read_u16(),static_cast<std::uint64_t>(static_cast<std::int64_t>(view.read_i32())),view.read_u32(),static_cast<std::uint64_t>(view.read_i64()),view.read_u64(),0,0,0,0,static_cast<std::uint8_t>(view.read_mode())};
 out.narrow=view.read_f32();out.wide=view.read_f64();a+=y;auto saved=a.bump();saved+=3;a+=1;out.words[9]=saved;out.words[10]=view.read_u64();
 Number r(x+1);out.words[11]=copied_finish(std::move(r));Number s(x+2);out.words[12]=copied_mutable_finish(std::move(s));Number t(x+3);discarded_touch(std::move(t));Number u(x+4);discarded_inspect(std::move(u));}
 out.state={native_ref_results::live_count(),native_ref_results::created_count(),native_ref_results::released_count()};return out;
}
`
