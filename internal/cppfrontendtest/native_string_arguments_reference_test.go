package cppfrontendtest

const nativeStringArgumentCPP = `
// @contract as_const { borrows: $1 }
// The free replace overloads update Text in place and return a borrowed result.
// @contract replace { borrows: $1 }
#include <array>
#include <iostream>
struct StringArgumentResult{std::array<std::string,18> values;std::array<std::uint64_t,1> flags;std::array<std::uint64_t,6> state;};
static StringArgumentResult string_argument_reference(const std::string& x,const std::string& y){
 using namespace string_arguments;reset();StringArgumentResult out{};
 {const std::string joined=x+y;
 Text a{std::string(x)},b{static_cast<const std::string&&>(std::string(y))},c{std::string_view(joined)};
 const auto first=std::as_const(a).read(),second=std::as_const(b).read(),third=std::as_const(c).read();
 const auto m1=a.replace(std::string(y)),m2=a.replace(static_cast<const std::string&&>(std::string(x)));
 const auto m3=std::string(a.replace(std::string_view(joined)));
 const auto f1=string_arguments::replace(b,std::string(x)),f2=string_arguments::replace(b,static_cast<const std::string&&>(std::string(y)));
 const auto f3=std::string(string_arguments::replace(b,std::string_view(joined)));
 const auto d=Text::create(std::string(x)),e=Text::create(static_cast<const std::string&&>(std::string(y))),f=Text::create(std::string_view(joined));
 const auto s1=d.read(),s2=e.read(),s3=f.read();
 const auto c1=c.replace(std::string(joined)),c2=c.replace(static_cast<const std::string&&>(std::string(joined)));
 const auto c3=std::string(c.replace(std::string_view(joined)));const auto equal=std::as_const(c).equal(std::string_view(joined));
 out.values={first,second,third,m1,m2,m3,f1,f2,f3,s1,s2,s3,c1,c2,c3,x,y,joined};out.flags={equal?UINT64_C(1):UINT64_C(0)};}
 out.state={live_count(),created_count(),released_count(),move_count(),const_move_count(),view_count()};return out;
}
` + nativeStringValueCodecCPP
